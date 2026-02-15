package main

import (
	"flag"
	"os"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	pair := flag.String("pair", "", "Language pair (e.g. fr:ro)")
	watch := flag.Bool("watch", false, "Watch mode: re-capture the selected region on a timer")
	speak := flag.Bool("speak", false, "Speak source text aloud after translation")
	interval := flag.Duration("interval", 1500*time.Millisecond, "Watch mode capture interval")
	image := flag.String("image", "", "Path to an image file to OCR (skip screen capture)")
	input := flag.String("input", "", "Path to a text file containing source sentences (batch mode)")
	output := flag.String("text-file", "", "Append translation pairs to this file")
	endpoint := flag.String("endpoint", "https://api.cerebras.ai/v1/chat/completions", "Chat completions API endpoint")
	model := flag.String("model", "gpt-oss-120b", "Model name")
	temperature := flag.Float64("temperature", 0.3, "Sampling temperature")
	maxTokens := flag.Int("max-tokens", 2048, "Maximum response tokens")
	timeout := flag.Duration("timeout", 30*time.Second, "HTTP request timeout")
	debug := flag.Bool("debug", false, "Enable debug logging to /tmp/trx/debug.log")
	flag.Parse()

	if *debug {
		debugEnabled = true
		initDebugLog()
		defer closeDebugLog()
	}

	loadEnvFile(".env")
	if home, err := os.UserHomeDir(); err == nil {
		loadEnvFile(filepath.Join(home, ".config", "trx", ".env"))
	}

	apiKey := os.Getenv("CEREBRAS_API_KEY")
	if apiKey == "" {
		exitf("CEREBRAS_API_KEY is not set")
	}

	if *pair == "" {
		exitf("--pair is required (e.g. --pair fr:ro)")
	}

	src, dst, err := parsePair(*pair)
	if err != nil {
		exitf("%v", err)
	}

	if err := checkDependencies(*image, *speak); err != nil {
		exitf("%v", err)
	}

	langSpec := buildOCRLangSpec(src, dst)

	cfg := tuiConfig{
		srcCode:      src,
		dstCode:      dst,
		apiKey:       apiKey,
		endpoint:     *endpoint,
		modelName:    *model,
		langSpec:     langSpec,
		temperature:  *temperature,
		maxTokens:    *maxTokens,
		httpTimeout:  *timeout,
		interval:     *interval,
		speakEnabled: *speak,
		watchEnabled: *watch,
		imagePath:    *image,
		outputFile:   *output,
		inputFile:    *input,
	}

	p := tea.NewProgram(newAppModel(cfg), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		exitf("TUI error: %v", err)
	}
}

func buildOCRLangSpec(src, dst string) string {
	spec := ocrLangMap[src]
	if d, ok := ocrLangMap[dst]; ok && d != spec {
		spec += "+" + d
	}
	if spec == "" {
		spec = "eng"
	}
	return spec
}
