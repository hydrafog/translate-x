package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	colorPrimary = lipgloss.Color("#7D56F4")
	colorSrc     = lipgloss.Color("#5B9BD5")
	colorDst     = lipgloss.Color("#73F59F")
	colorDim     = lipgloss.Color("#626262")
	colorBorder  = lipgloss.Color("#444444")
	colorWarn    = lipgloss.Color("#FDBE4B")
	colorErr     = lipgloss.Color("#FF6B6B")
	colorAccent  = lipgloss.Color("#E94560")

	titleStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Background(colorPrimary).Padding(0, 2).MarginTop(1)
	pairStyle      = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary).MarginTop(1)
	modeStyle      = lipgloss.NewStyle().Bold(true).Foreground(colorWarn).MarginTop(1)
	srcLabel       = lipgloss.NewStyle().Bold(true).Foreground(colorSrc)
	dstLabel       = lipgloss.NewStyle().Bold(true).Foreground(colorDst)

	srcTextStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FAFAFA"))
	dstTextStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FAFAFA"))
	analysisBox   = lipgloss.NewStyle().Border(lipgloss.HiddenBorder()).Padding(0, 0).MarginTop(1)
	analysisLabel = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary)

	errStyle  = lipgloss.NewStyle().Foreground(colorErr).Bold(true)
	dimStyle  = lipgloss.NewStyle().Foreground(colorDim).Italic(true)
	keyStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Background(lipgloss.Color("#383838")).Padding(0, 1)
	helpStyle = lipgloss.NewStyle().Foreground(colorDim)
	speakIcon = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	spinStyle = lipgloss.NewStyle().Foreground(colorPrimary)
)

type regionSelectedMsg struct {
	geometry string
	err      error
}
type processResultMsg struct {
	ocrText, response, cleanSource, final string
	skipped                               bool
	err                                   error
}
type batchLoadedMsg struct {
	items []string
	err   error
}
type speakDoneMsg struct{ err error }
type tickMsg struct{}

type tuiConfig struct {
	srcCode, dstCode                      string
	apiKey, endpoint, modelName, langSpec string
	temperature                           float64
	maxTokens                             int
	httpTimeout, interval                 time.Duration
	speakEnabled, watchEnabled            bool
	imagePath, outputFile, inputFile      string
}

type appState int

const (
	stateInit appState = iota
	stateSelecting
	stateProcessing
	stateResult
	stateError
)

type appModel struct {
	cfg       tuiConfig
	state     appState
	statusMsg string

	sourceText, cleanSource, response, translation, errMsg string

	geometry string
	dedupe   *dedupeState

	batchItems []string
	batchIdx   int

	speaking bool

	spin    spinner.Model
	vp      viewport.Model
	vpReady bool
	w, h    int
}

func newAppModel(cfg tuiConfig) appModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinStyle
	return appModel{cfg: cfg, state: stateInit, statusMsg: "Starting…", dedupe: newDedupeState(), spin: s}
}

func (m appModel) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spin.Tick}
	if m.cfg.inputFile != "" {
		cmds = append(cmds, m.loadBatchCmd())
	} else if m.cfg.watchEnabled {
		m.statusMsg = "Select a screen region…"
		cmds = append(cmds, m.selectRegionCmd())
	} else {
		m.statusMsg = "Capturing…"
		cmds = append(cmds, m.captureAndProcessCmd())
	}
	return tea.Batch(cmds...)
}

func (m appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "s":
			if m.cleanSource != "" && !m.speaking {
				m.speaking = true
				cmds = append(cmds, m.speakCmd(m.cleanSource, m.cfg.srcCode))
			}
		case "t":
			if m.translation != "" && !m.speaking {
				m.speaking = true
				cmds = append(cmds, m.speakCmd(m.translation, m.cfg.dstCode))
			}
		case "r":
			if m.cfg.watchEnabled && m.geometry != "" && m.state == stateResult {
				m.state = stateProcessing
				m.statusMsg = "Refreshing…"
				cmds = append(cmds, m.watchCycleCmd())
			}
		}

	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		bodyH := m.h - 5
		if bodyH < 4 {
			bodyH = 4
		}
		if !m.vpReady {
			m.vp = viewport.New(m.w-2, bodyH)
			m.vpReady = true
		} else {
			m.vp.Width = m.w - 2
			m.vp.Height = bodyH
		}

	case spinner.TickMsg:
		var c tea.Cmd
		m.spin, c = m.spin.Update(msg)
		cmds = append(cmds, c)

	case regionSelectedMsg:
		if msg.err != nil {
			m.state, m.errMsg = stateError, msg.err.Error()
		} else {
			m.geometry = msg.geometry
			m.state, m.statusMsg = stateProcessing, "Watching…"
			cmds = append(cmds, m.watchCycleCmd())
		}

	case processResultMsg:
		if msg.err != nil {
			m.state, m.errMsg = stateError, msg.err.Error()
			if m.cfg.watchEnabled {
				cmds = append(cmds, m.tickAfter())
			}
		} else if msg.skipped {
			if m.cfg.watchEnabled {
				cmds = append(cmds, m.tickAfter())
			}
		} else {
			m.state = stateResult
			m.sourceText = msg.ocrText
			m.cleanSource = msg.cleanSource
			m.response = msg.response
			m.translation = msg.final
			if m.vpReady {
				m.vp.SetContent(m.renderBody())
				m.vp.GotoTop()
			}
			if m.cfg.outputFile != "" {
				_ = appendTranslationPair(m.cfg.outputFile, m.cfg.srcCode, m.cfg.dstCode, m.cleanSource, msg.final)
			}
			if m.cfg.speakEnabled && !m.speaking {
				m.speaking = true
				cmds = append(cmds, m.speakCmd(m.cleanSource, m.cfg.srcCode))
			}
			if m.cfg.watchEnabled {
				cmds = append(cmds, m.tickAfter())
			}
			if m.cfg.inputFile != "" {
				m.batchIdx++
				if m.batchIdx < len(m.batchItems) {
					m.statusMsg = fmt.Sprintf("Translating %d/%d…", m.batchIdx+1, len(m.batchItems))
					cmds = append(cmds, m.batchItemCmd())
				}
			}
		}

	case batchLoadedMsg:
		if msg.err != nil {
			m.state, m.errMsg = stateError, msg.err.Error()
		} else if len(msg.items) == 0 {
			m.state, m.errMsg = stateError, "Input file has no translatable text"
		} else {
			m.batchItems = msg.items
			m.batchIdx = 0
			m.state, m.statusMsg = stateProcessing, fmt.Sprintf("Translating 1/%d…", len(msg.items))
			cmds = append(cmds, m.batchItemCmd())
		}

	case speakDoneMsg:
		m.speaking = false

	case tickMsg:
		if m.cfg.watchEnabled && m.geometry != "" {
			m.state, m.statusMsg = stateProcessing, "Scanning…"
			cmds = append(cmds, m.watchCycleCmd())
		}
	}

	if m.vpReady {
		var c tea.Cmd
		m.vp, c = m.vp.Update(msg)
		cmds = append(cmds, c)
	}
	return m, tea.Batch(cmds...)
}

func (m appModel) View() string {
	header := m.renderHeader()
	footer := m.renderFooter()

	var body string
	switch m.state {
	case stateInit, stateSelecting:
		body = "\n  " + m.spin.View() + " " + modeStyle.Render(m.statusMsg) + "\n\n" + dimStyle.Render("  Point and drag to select a screen region")
	case stateProcessing:
		if m.cleanSource != "" {
			body = m.bodyOrVP() + "\n\n  " + m.spin.View() + " " + modeStyle.Render(m.statusMsg)
		} else {
			body = "\n  " + m.spin.View() + " " + modeStyle.Render(m.statusMsg)
		}
	case stateResult:
		body = m.bodyOrVP()
	case stateError:
		body = "\n  " + errStyle.Render("✗ "+m.errMsg)
		if m.cfg.watchEnabled {
			body += "\n\n" + dimStyle.Render("  Retrying…")
		}
	}
	return header + "\n" + body + "\n" + footer
}

func (m appModel) bodyOrVP() string {
	if m.vpReady {
		m.vp.SetContent(m.renderBody())
		return m.vp.View()
	}
	return m.renderBody()
}

func (m appModel) selectRegionCmd() tea.Cmd {
	return func() tea.Msg {
		g, err := selectRegionGeometry()
		return regionSelectedMsg{g, err}
	}
}

func (m appModel) watchCycleCmd() tea.Cmd {
	return func() tea.Msg {
		cap, cl, err := captureRegionFromGeometry(m.geometry)
		if err != nil {
			return processResultMsg{err: err}
		}
		ocr, resp, fin, err := processImage(cap, cl, m.cfg.langSpec, m.cfg.srcCode, m.cfg.dstCode, m.cfg.apiKey, m.cfg.endpoint, m.cfg.modelName, m.cfg.temperature, m.cfg.maxTokens, m.cfg.httpTimeout, m.dedupe)
		if err != nil {
			return processResultMsg{err: err}
		}
		if strings.TrimSpace(resp) == "" {
			return processResultMsg{skipped: true}
		}
		cs := ocr
		if c := extractCleanSource(resp); c != "" {
			cs = c
		}
		return processResultMsg{ocrText: ocr, response: resp, cleanSource: cs, final: fin}
	}
}

func (m appModel) captureAndProcessCmd() tea.Cmd {
	return func() tea.Msg {
		path := m.cfg.imagePath
		var cleanup func()
		if path == "" {
			c, cl, err := captureRegion()
			if err != nil {
				return processResultMsg{err: fmt.Errorf("capture failed: %v", err)}
			}
			path, cleanup = c, cl
		}
		ocr, resp, fin, err := processImage(path, cleanup, m.cfg.langSpec, m.cfg.srcCode, m.cfg.dstCode, m.cfg.apiKey, m.cfg.endpoint, m.cfg.modelName, m.cfg.temperature, m.cfg.maxTokens, m.cfg.httpTimeout, newDedupeState())
		if err != nil {
			return processResultMsg{err: err}
		}
		cs := ocr
		if c := extractCleanSource(resp); c != "" {
			cs = c
		}
		return processResultMsg{ocrText: ocr, response: resp, cleanSource: cs, final: fin}
	}
}

func (m appModel) loadBatchCmd() tea.Cmd {
	return func() tea.Msg {
		items, err := loadSourceTextsFromFile(m.cfg.inputFile, m.cfg.srcCode)
		return batchLoadedMsg{items, err}
	}
}

func (m appModel) batchItemCmd() tea.Cmd {
	idx := m.batchIdx
	if idx >= len(m.batchItems) {
		return nil
	}
	txt := m.batchItems[idx]
	return func() tea.Msg {
		resp, fin, err := processSourceText(txt, m.cfg.srcCode, m.cfg.dstCode, m.cfg.apiKey, m.cfg.endpoint, m.cfg.modelName, m.cfg.temperature, m.cfg.maxTokens, m.cfg.httpTimeout, nil)
		if err != nil {
			return processResultMsg{err: err}
		}
		cs := txt
		if c := extractCleanSource(resp); c != "" {
			cs = c
		}
		return processResultMsg{ocrText: txt, response: resp, cleanSource: cs, final: fin}
	}
}

func (m appModel) speakCmd(text, lang string) tea.Cmd {
	return func() tea.Msg {
		err := speakText(text, lang)
		return speakDoneMsg{err}
	}
}

func (m appModel) tickAfter() tea.Cmd {
	d := m.cfg.interval
	return tea.Tick(d, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m appModel) renderHeader() string {
	sn, dn := langFullName(m.cfg.srcCode), langFullName(m.cfg.dstCode)
	mode := "single"
	if m.cfg.watchEnabled {
		mode = "● watching"
	} else if m.cfg.inputFile != "" {
		mode = fmt.Sprintf("batch %d/%d", m.batchIdx+1, max(len(m.batchItems), 1))
	}
	left := titleStyle.Render("🌐 trx")
	mid := pairStyle.Render(fmt.Sprintf("  %s → %s", sn, dn))
	right := modeStyle.Render(mode)
	if m.speaking {
		right += "  " + speakIcon.Render("🔊")
	}
	w := m.w
	if w < 40 {
		w = 80
	}
	gap := w - lipgloss.Width(left) - lipgloss.Width(mid) - lipgloss.Width(right) - 2
	if gap < 1 {
		gap = 1
	}
	return left + mid + strings.Repeat(" ", gap) + right
}

func (m appModel) renderBody() string {
	w := m.w - 4
	if w < 40 {
		w = 76
	}
	var parts []string
	
	if m.cleanSource != "" || m.translation != "" {
		stBlock := ""
		if m.cleanSource != "" {
			sn := strings.ToUpper(m.cfg.srcCode)
			stBlock += srcLabel.Render(sn+": ") + srcTextStyle.Render(m.cleanSource) + "\n"
		}
		if m.translation != "" {
			dn := strings.ToUpper(m.cfg.dstCode)
			stBlock += dstLabel.Render(dn+": ") + dstTextStyle.Render(m.translation)
		}
		parts = append(parts, stBlock)
	}

	if m.response != "" {
		a := extractAnalysis(m.response)
		if a != "" {
			parts = append(parts, analysisLabel.Render("✦ Analysis")+"\n"+analysisBox.Width(w).Render(a))
		}
	}
	return strings.Join(parts, "\n\n")
}

func (m appModel) renderFooter() string {
	var k []string
	if m.cleanSource != "" {
		k = append(k, keyStyle.Render("s")+" "+helpStyle.Render("speak source"))
	}
	if m.translation != "" {
		k = append(k, keyStyle.Render("t")+" "+helpStyle.Render("speak translation"))
	}
	if m.cfg.watchEnabled {
		k = append(k, keyStyle.Render("r")+" "+helpStyle.Render("refresh"))
	}
	k = append(k, keyStyle.Render("↑↓")+" "+helpStyle.Render("scroll"))
	k = append(k, keyStyle.Render("q")+" "+helpStyle.Render("quit"))
	return "\n " + strings.Join(k, "   ")
}

func extractAnalysis(response string) string {
	lines := strings.Split(response, "\n")
	var out []string
	inAnalysis := false
	
	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		lower := strings.ToLower(trimmed)

		if strings.Contains(lower, "**analysis") || strings.Contains(lower, "analysis:") || strings.Contains(lower, "## analysis") {
			inAnalysis = true
			continue 
		}
		
		if inAnalysis {
			out = append(out, l)
		}
	}
	
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func langFullName(code string) string {
	m := map[string]string{
		"en": "English", "fr": "Français", "ro": "Română",
		"ja": "日本語", "de": "Deutsch", "es": "Español",
		"it": "Italiano", "pt": "Português", "nl": "Nederlands",
		"ru": "Русский", "zh": "中文", "ko": "한국어",
	}
	if n, ok := m[code]; ok {
		return n
	}
	return strings.ToUpper(code)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
