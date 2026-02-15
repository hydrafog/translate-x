package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var edgeTTSVoices = map[string]string{
	"en": "en-US-AriaNeural",
	"fr": "fr-FR-DeniseNeural",
	"ro": "ro-RO-AlinaNeural",
	"ja": "ja-JP-NanamiNeural",
	"de": "de-DE-KatjaNeural",
	"es": "es-ES-ElviraNeural",
	"it": "it-IT-ElsaNeural",
	"pt": "pt-BR-FranciscaNeural",
	"nl": "nl-NL-ColetteNeural",
	"ru": "ru-RU-SvetlanaNeural",
	"zh": "zh-CN-XiaoxiaoNeural",
	"ko": "ko-KR-SunHiNeural",
}

func getVoice(lang string) string {
	
	short := strings.ToLower(lang)
	if idx := strings.Index(short, "-"); idx != -1 {
		short = short[:idx]
	}
	if v, ok := edgeTTSVoices[short]; ok {
		return v
	}
	return "en-US-AriaNeural" 
}

func speakText(text, lang string) error {
	if text == "" {
		return nil
	}

	voice := getVoice(lang)
	
	tmpDir := os.TempDir()
	outFile := filepath.Join(tmpDir, fmt.Sprintf("trx_tts_%d_%d.mp3", os.Getpid(), time.Now().UnixNano()))
	
	cmd := exec.Command("edge-tts", "--voice", voice, "--text", text, "--write-media", outFile)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("edge-tts failed: %v, output: %s", err, out)
	}

	playCmd := exec.Command("mpv", "--no-terminal", outFile)
	if err := playCmd.Run(); err != nil {
		return fmt.Errorf("mpv playback failed: %v", err)
	}

	os.Remove(outFile)
	return nil
}

func isTTSAvailable() bool {
	_, err := exec.LookPath("edge-tts")
	if err != nil {
		return false
	}
	_, err = exec.LookPath("mpv")
	return err == nil
}
