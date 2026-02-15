package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/reflow/wordwrap"
)

const (
	iconGlobe   = "\uf0ac"
	iconArrow   = "\uf061"
	iconAnalyze = "\uf02d"
	iconSpeak   = "\uf028"
	iconErr     = "\uf057"
	iconSrc     = "\uf075"
	iconDst     = "\uf0e6"
	iconScroll  = "\uf07d"
	iconPause   = "\uf04c"
	iconPlay    = "\uf04b"
	iconBatch   = "\uf0c5"
)

const (
	padLeft = 2
	padIcon = 2
)

var (
	colorPrimary = lipgloss.Color("#7D56F4")
	colorSrc     = lipgloss.Color("#5B9BD5")
	colorDst     = lipgloss.Color("#73F59F")
	colorDim     = lipgloss.Color("#626262")
	colorWarn    = lipgloss.Color("#FDBE4B")
	colorErr     = lipgloss.Color("#FF6B6B")
	colorFg      = lipgloss.Color("#FAFAFA")
	colorKeyBg   = lipgloss.Color("#383838")
	colorSep     = lipgloss.Color("#3A3A3A")
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorFg).
			Background(colorPrimary).
			Padding(0, 2)

	pairStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary)

	modeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorWarn)

	srcLabelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorSrc)

	dstLabelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorDst)

	textStyle = lipgloss.NewStyle().
			Foreground(colorFg)

	sectionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorPrimary)

	sepStyle = lipgloss.NewStyle().
			Foreground(colorSep)

	errStyle = lipgloss.NewStyle().
			Foreground(colorErr).
			Bold(true)

	dimStyle = lipgloss.NewStyle().
			Foreground(colorDim).
			Italic(true)

	keyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorFg).
			Background(colorKeyBg).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(colorDim)

	spinStyle = lipgloss.NewStyle().
			Foreground(colorPrimary)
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
type bodyRenderedMsg struct {
	content string
	request int
}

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
	paused   bool

	spin    spinner.Model
	vp      viewport.Model
	vpReady bool
	w, h    int

	bodyCache string
	bodyDirty bool

	renderingBody bool
	bodyRenderReq int

	pendingWatchTick bool
}

func newAppModel(cfg tuiConfig) appModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinStyle
	return appModel{
		cfg:       cfg,
		state:     stateInit,
		statusMsg: randomStatus(initStatuses),
		dedupe:    newDedupeState(),
		spin:      s,
		bodyDirty: true,
	}
}

var initStatuses = []string{
	"Starting\u2026",
	"Working\u2026",
	"Consulting the language spirits\u2026",
	"Brewing translations\u2026",
	"Convincing OCR to cooperate\u2026",
	"Teaching bytes new words\u2026",
}

var processingStatuses = []string{
	"Working\u2026",
	"Crunching words\u2026",
	"Decoding glyphs\u2026",
	"Summoning grammar\u2026",
	"Untangling syntax\u2026",
}

func randomStatus(options []string) string {
	if len(options) == 0 {
		return "Working\u2026"
	}
	idx := int(time.Now().UnixNano() % int64(len(options)))
	if idx < 0 {
		idx = -idx
	}
	return options[idx]
}

func lpad() string { return strings.Repeat(" ", padLeft) }

func ipad() string { return strings.Repeat(" ", padIcon) }

func sep(w int) string {
	sw := w - padLeft*2
	if sw < 10 {
		sw = 40
	}
	return lpad() + sepStyle.Render(strings.Repeat("\u2500", sw))
}

func (m appModel) Init() tea.Cmd {
	cmds := []tea.Cmd{m.spin.Tick}
	if m.cfg.inputFile != "" {
		m.statusMsg = randomStatus(processingStatuses)
		cmds = append(cmds, m.loadBatchCmd())
	} else if m.cfg.watchEnabled {
		m.statusMsg = randomStatus([]string{"Select a screen region\u2026", "Pick an area and we roll\u2026", "Point and drag to start\u2026"})
		cmds = append(cmds, m.selectRegionCmd())
	} else {
		m.statusMsg = randomStatus([]string{"Capturing\u2026", "Working\u2026", "Taking a snapshot\u2026"})
		cmds = append(cmds, m.captureAndProcessCmd())
	}
	return tea.Batch(cmds...)
}

func (m appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "ctrl+q":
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
				m.statusMsg = randomStatus([]string{"Refreshing\u2026", "Rescanning\u2026", "Working\u2026"})
				cmds = append(cmds, m.watchCycleCmd())
			}
		case "o":
			if !m.cfg.watchEnabled && m.cfg.inputFile == "" && m.state != stateProcessing {
				m.state = stateProcessing
				m.statusMsg = randomStatus([]string{"Capturing\u2026", "Working\u2026", "Snapshot in progress\u2026"})
				cmds = append(cmds, m.captureAndProcessCmd())
			}
		case "p", " ":

			if m.cfg.watchEnabled && m.geometry != "" {
				m.paused = !m.paused
			}
		}

	case tea.WindowSizeMsg:
		prevW, prevH := m.w, m.h
		m.w, m.h = msg.Width, msg.Height

		headerLines := 3
		footerLines := 2
		chrome := headerLines + footerLines + 2
		bodyH := m.h - chrome
		if bodyH < 4 {
			bodyH = 4
		}
		if !m.vpReady {
			m.vp = viewport.New(m.w, bodyH)
			m.vpReady = true
			m.bodyDirty = true
		} else {
			m.vp.Width = m.w
			m.vp.Height = bodyH
			if prevW != m.w || prevH != m.h {
				m.bodyDirty = true
			}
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
			m.state, m.statusMsg = stateProcessing, randomStatus([]string{"Watching\u2026", "Scanning live\u2026", "Working\u2026"})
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
			} else {
				m.state = stateSelecting
				m.statusMsg = "Selection cancelled. Press o to retry"
				m.errMsg = ""
			}
		} else {
			m.state = stateResult
			m.errMsg = ""
			m.sourceText = msg.ocrText
			m.cleanSource = msg.cleanSource
			m.response = msg.response
			m.translation = msg.final
			m.bodyDirty = true
			m.state = stateProcessing
			m.statusMsg = randomStatus([]string{"Rendering\u2026", "Formatting output\u2026", "Almost there\u2026"})
			if m.cfg.outputFile != "" {
				_ = appendTranslationPair(m.cfg.outputFile, m.cfg.srcCode, m.cfg.dstCode, m.cleanSource, msg.final)
			}
			if m.cfg.watchEnabled {
				m.pendingWatchTick = true
			}
			if m.cfg.inputFile != "" {
				m.batchIdx++
				if m.batchIdx < len(m.batchItems) {
					m.statusMsg = fmt.Sprintf("Translating %d/%d\u2026", m.batchIdx+1, len(m.batchItems))
					cmds = append(cmds, m.batchItemCmd())
				}
			}
		}

	case bodyRenderedMsg:
		if msg.request == m.bodyRenderReq {
			m.bodyCache = msg.content
			if m.vpReady {
				m.vp.SetContent(m.bodyCache)
				m.vp.GotoTop()
			}
			m.renderingBody = false
			if m.state == stateProcessing {
				m.state = stateResult
			}
			if m.pendingWatchTick {
				m.pendingWatchTick = false
				cmds = append(cmds, m.tickAfter())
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
			m.state, m.statusMsg = stateProcessing, fmt.Sprintf("%s 1/%d", randomStatus([]string{"Translating\u2026", "Working\u2026", "Teaching mode\u2026"}), len(msg.items))
			cmds = append(cmds, m.batchItemCmd())
		}

	case speakDoneMsg:
		m.speaking = false
		if msg.err != nil {
			m.errMsg = "TTS: " + msg.err.Error()
			debugf("tts error: %v", msg.err)
		}

	case tickMsg:
		if m.cfg.watchEnabled && m.geometry != "" && !m.paused {
			m.state, m.statusMsg = stateProcessing, randomStatus([]string{"Scanning\u2026", "Watching\u2026", "Working\u2026"})
			cmds = append(cmds, m.watchCycleCmd())
		} else if m.paused {

			cmds = append(cmds, m.tickAfter())
		}
	}

	if m.vpReady {
		var c tea.Cmd
		m.vp, c = m.vp.Update(msg)
		cmds = append(cmds, c)
	}
	if m.bodyDirty && !m.renderingBody {
		m.bodyRenderReq++
		req := m.bodyRenderReq
		m.bodyDirty = false
		m.renderingBody = true
		cmds = append(cmds, m.renderBodyCmd(req))
	}
	return m, tea.Batch(cmds...)
}

func (m appModel) View() string {
	header := m.renderHeader()
	footer := m.renderFooter()

	var body string
	switch m.state {
	case stateInit, stateSelecting:
		body = "\n" + lpad() + m.spin.View() + " " + modeStyle.Render(m.statusMsg) +
			"\n\n" + lpad() + dimStyle.Render("Point and drag to select a screen region")
	case stateProcessing:
		if m.cleanSource != "" {
			body = m.bodyOrVP() + "\n\n" + lpad() + m.spin.View() + " " + modeStyle.Render(m.statusMsg)
		} else {
			body = "\n" + lpad() + m.spin.View() + " " + modeStyle.Render(m.statusMsg)
		}
	case stateResult:
		body = m.bodyOrVP()
	case stateError:
		body = "\n" + lpad() + errStyle.Render(iconErr+ipad()+m.errMsg)
		if m.cfg.watchEnabled {
			body += "\n\n" + lpad() + dimStyle.Render("Retrying\u2026")
		}
	}
	return header + "\n" + body + "\n" + footer
}

func (m appModel) bodyOrVP() string {
	if m.vpReady {
		return m.vp.View()
	}
	return m.bodyCache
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
		if c := extractCleanSource(resp, supportedLangs[m.cfg.srcCode]); c != "" {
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
				if isSelectionCancelledErr(err) {
					return processResultMsg{skipped: true}
				}
				return processResultMsg{err: fmt.Errorf("capture failed: %v", err)}
			}
			path, cleanup = c, cl
		}
		ocr, resp, fin, err := processImage(path, cleanup, m.cfg.langSpec, m.cfg.srcCode, m.cfg.dstCode, m.cfg.apiKey, m.cfg.endpoint, m.cfg.modelName, m.cfg.temperature, m.cfg.maxTokens, m.cfg.httpTimeout, newDedupeState())
		if err != nil {
			return processResultMsg{err: err}
		}
		cs := ocr
		if c := extractCleanSource(resp, supportedLangs[m.cfg.srcCode]); c != "" {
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
		if c := extractCleanSource(resp, supportedLangs[m.cfg.srcCode]); c != "" {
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

func (m appModel) renderBodyCmd(request int) tea.Cmd {
	modelCopy := m
	return func() tea.Msg {
		return bodyRenderedMsg{content: modelCopy.renderBody(), request: request}
	}
}

func (m appModel) renderHeader() string {
	sn, dn := langFullName(m.cfg.srcCode), langFullName(m.cfg.dstCode)

	left := titleStyle.Render(iconGlobe + ipad() + "trx")
	pairText := sn + " " + iconArrow + " " + dn

	w := m.w
	if w < 40 {
		w = 80
	}

	maxTail := w - lipgloss.Width(left) - padLeft - 1
	if maxTail < 12 {
		maxTail = 12
	}
	tail := pairStyle.Render(truncateText(pairText, maxTail))

	gap := w - lipgloss.Width(left) - lipgloss.Width(tail) - padLeft
	if gap < 1 {
		gap = 1
	}

	headerLine := lpad() + left + strings.Repeat(" ", gap) + tail

	return "\n" + headerLine + "\n" + sep(w)
}

func (m appModel) renderBody() string {
	w := m.w - padLeft*2
	if w < 40 {
		w = 76
	}

	var parts []string

	if m.cleanSource != "" || m.translation != "" {
		var lines []string
		if m.cleanSource != "" {
			sn := strings.ToUpper(m.cfg.srcCode)
			label := lpad() + srcLabelStyle.Render(iconSrc+ipad()+sn+":") + " "
			avail := w - lipgloss.Width(label)
			if avail < 12 {
				avail = 12
			}
			wrapped := wordwrap.String(m.cleanSource, avail)
			indent := strings.Repeat(" ", lipgloss.Width(label))
			for i, line := range strings.Split(wrapped, "\n") {
				if i == 0 {
					lines = append(lines, label+textStyle.Render(line))
				} else {
					lines = append(lines, indent+textStyle.Render(line))
				}
			}
		}
		if m.translation != "" {
			dn := strings.ToUpper(m.cfg.dstCode)
			label := lpad() + dstLabelStyle.Render(iconDst+ipad()+dn+":") + " "
			avail := w - lipgloss.Width(label)
			if avail < 12 {
				avail = 12
			}
			wrapped := wordwrap.String(m.translation, avail)
			indent := strings.Repeat(" ", lipgloss.Width(label))
			for i, line := range strings.Split(wrapped, "\n") {
				if i == 0 {
					lines = append(lines, label+textStyle.Render(line))
				} else {
					lines = append(lines, indent+textStyle.Render(line))
				}
			}
		}
		parts = append(parts, strings.Join(lines, "\n"))
	}

	if m.response != "" {
		a := extractAnalysis(m.response)
		if a != "" {
			rendered := renderMarkdown(a, w-padLeft)
			rendered = strings.TrimLeft(rendered, "\n")
			indented := indentBlock(rendered, lpad())
			parts = append(parts,
				sep(m.w)+"\n"+
					lpad()+sectionStyle.Render(iconAnalyze+ipad()+"Analysis")+
					"\n"+indented)
		}
	}
	return strings.Join(parts, "\n")
}

func truncateText(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxWidth {
		return s
	}
	if maxWidth == 1 {
		return "…"
	}
	runes := []rune(s)
	for len(runes) > 0 && lipgloss.Width(string(runes))+1 > maxWidth {
		runes = runes[:len(runes)-1]
	}
	return strings.TrimRight(string(runes), " ") + "…"
}

func indentBlock(text, prefix string) string {
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if strings.TrimSpace(l) != "" {
			lines[i] = prefix + l
		}
	}
	return strings.Join(lines, "\n")
}

func renderMarkdown(md string, width int) string {
	if width < 20 {
		width = 76
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return strings.TrimRight(md, "\n")
	}
	out, err := r.Render(md)
	if err != nil {
		return strings.TrimRight(md, "\n")
	}
	return strings.TrimRight(out, "\n")
}

func (m appModel) renderFooter() string {
	w := m.w
	if w < 40 {
		w = 80
	}
	sw := w - padLeft*2
	if sw < 10 {
		sw = 40
	}

	var k []string
	if m.cleanSource != "" {
		k = append(k, keyStyle.Render("s")+ipad()+helpStyle.Render("Speak source"))
	}
	if m.translation != "" {
		k = append(k, keyStyle.Render("t")+ipad()+helpStyle.Render("Speak target"))
	}
	if m.cfg.watchEnabled {
		k = append(k, keyStyle.Render("r")+ipad()+helpStyle.Render("Refresh"))
		if m.paused {
			k = append(k, keyStyle.Render("p")+ipad()+helpStyle.Render("Resume"))
		} else {
			k = append(k, keyStyle.Render("p")+ipad()+helpStyle.Render("Pause"))
		}
	} else if m.cfg.inputFile == "" {
		k = append(k, keyStyle.Render("o")+ipad()+helpStyle.Render("Manual OCR"))
	}
	k = append(k, keyStyle.Render(iconScroll)+ipad()+helpStyle.Render("Scroll"))
	k = append(k, keyStyle.Render("q")+ipad()+helpStyle.Render("Quit"))
	if m.errMsg != "" && m.state != stateError {
		k = append(k, errStyle.Render(m.errMsg))
	}

	line := strings.Join(k, "   ")
	line = lipgloss.NewStyle().Width(sw).MaxWidth(sw).Render(line)

	return sep(w) + "\n" + lpad() + line
}

func isSelectionCancelledErr(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "selection cancelled") || strings.Contains(s, "selection canceled")
}

func extractAnalysis(response string) string {
	lines := strings.Split(response, "\n")
	var out []string
	inAnalysis := false

	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		lower := strings.ToLower(trimmed)

		if strings.Contains(lower, "**source") || strings.Contains(lower, "source language") {
			inAnalysis = false
			continue
		}
		if strings.Contains(lower, "**target") || strings.Contains(lower, "target language") {
			inAnalysis = false
			continue
		}

		if !inAnalysis {
			if strings.Contains(lower, "**analysis") || strings.Contains(lower, "analysis:") ||
				strings.Contains(lower, "## analysis") ||
				strings.Contains(lower, "**vocabulary") || strings.Contains(lower, "## vocabulary") ||
				strings.Contains(lower, "**verbs") || strings.Contains(lower, "## verbs") {
				inAnalysis = true
				continue
			}
		}

		if inAnalysis {
			if strings.Contains(lower, "**vocabulary") || strings.Contains(lower, "## vocabulary") ||
				strings.Contains(lower, "**verbs") || strings.Contains(lower, "## verbs") {
				out = append(out, "")
			}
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
