# trx

A simple Linux CLI for screen-region OCR + translation:
1. Select a screen region
2. OCR the captured image with Tesseract
3. Translate + explain with Cerebras API

![trx TUI Screenshot](assets/tui_screenshot.png)

## Features
- Language pair syntax like `fr:ro`
- Support for multiple languages (`ja`, `en`, `fr`, `ro`, `de`, `es`, `it`, `pt`, `nl`, `ru`, `zh`, `ko`)
- Uses Cerebras chat completions API
- Vocabulary-focused breakdown (Analysis, Vocabulary, Verbs)
- Text-to-Speech (TTS) support via `edge-tts`
- Interactive TUI (Bubble Tea)
- Watch mode (`--watch`) to track screen changes

## Requirements
- `CEREBRAS_API_KEY` environment variable
- Linux screenshot tools:
  - Wayland: `slurp` + `grim`
  - X11: `maim` (with `slop`)
- `tesseract` with language data
- `edge-tts` and `mpv` (for speech)

## NixOS / flakes
```bash
nix develop
```

## Build
```bash
go build -o bin/trx ./cmd/trx
```

## Usage
```bash
# Snapshot mode
./bin/trx --pair fr:ro

# Watch mode (automatic updates every 1.5s)
./bin/trx --pair fr:ro --watch

# With TTS enabled
./bin/trx --pair ja:en --speak

# Batch mode from text file
./bin/trx --pair fr:ro --input ./text.txt --text-file ./translations.txt
```

## Shortcuts (TUI)
- `s`: Speak Source
- `t`: Speak Translation
- `r`: Force Refresh (Watch mode)
- `o`: Manual OCR capture (non-watch mode)
- `q`: Quit
