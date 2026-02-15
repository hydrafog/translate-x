package main

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

type dedupeState struct {
	recent []string
}

func newDedupeState() *dedupeState {
	return &dedupeState{recent: make([]string, 0, 16)}
}

func (d *dedupeState) shouldSkip(canonical string) bool {
	if d == nil {
		return false
	}
	for _, prev := range d.recent {
		if prev == canonical {
			return true
		}
		if textsSimilar(prev, canonical, 0.90) {
			return true
		}
	}
	return false
}

func (d *dedupeState) remember(canonical string) {
	if d == nil || canonical == "" {
		return
	}
	
	for _, prev := range d.recent {
		if prev == canonical {
			return
		}
	}
	if len(d.recent) >= 16 {
		d.recent = d.recent[1:]
	}
	d.recent = append(d.recent, canonical)
}

func processSourceText(sourceText, src, dst, apiKey, endpoint, model string, temperature float64, maxTokens int, timeout time.Duration, dedupe *dedupeState) (string, string, error) {
	if strings.TrimSpace(sourceText) == "" {
		return "", "", fmt.Errorf("empty source text")
	}

	canonical := canonicalizeForDedup(sourceText)
	if strings.TrimSpace(canonical) == "" {
		debugf("source text canonical form empty; skipping API request")
		return "", "", nil
	}

	if dedupe != nil && dedupe.shouldSkip(canonical) {
		debugf("source text unchanged or highly similar to recent OCR; skipping API request")
		return "", "", nil
	}

	prompt := buildPrompt(src, dst, sourceText)
	debugf("sending request to cerebras")
	response, err := callCerebras(endpoint, apiKey, model, temperature, maxTokens, prompt, timeout)
	if err != nil {
		return "", "", fmt.Errorf("translation request failed: %v", err)
	}

	if dedupe != nil {
		dedupe.remember(canonical)
	}

	final := extractFinalTranslation(response, dst, supportedLangs[dst])
	return response, final, nil
}

func processImage(path string, cleanup func(), langSpec, src, dst, apiKey, endpoint, model string, temperature float64, maxTokens int, timeout time.Duration, dedupe *dedupeState) (string, string, string, error) {
	if cleanup != nil {
		defer cleanup()
	}

	debugf("running OCR with langs=%s", langSpec)
	ocrStart := time.Now()
	oCRText, err := runOCR(path, langSpec)
	if err != nil {
		return "", "", "", fmt.Errorf("ocr failed: %v", err)
	}
	debugf("OCR completed in %s (chars=%d)", time.Since(ocrStart).Round(time.Millisecond), len(oCRText))
	if strings.TrimSpace(oCRText) == "" {
		return "", "", "", fmt.Errorf("ocr returned empty text")
	}

	response, final, err := processSourceText(oCRText, src, dst, apiKey, endpoint, model, temperature, maxTokens, timeout, dedupe)
	if err != nil {
		return oCRText, "", "", err
	}
	return oCRText, response, final, nil
}

func canonicalizeForDedup(text string) string {
	var builder strings.Builder
	builder.Grow(len(text))
	lastSpace := false
	for _, r := range strings.ToLower(text) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			builder.WriteRune(r)
			lastSpace = false
			continue
		}
		if unicode.IsSpace(r) && !lastSpace {
			builder.WriteByte(' ')
			lastSpace = true
		}
	}
	return strings.TrimSpace(builder.String())
}

func textsSimilar(previous, current string, threshold float64) bool {
	if previous == "" || current == "" {
		return false
	}
	if previous == current {
		return true
	}
	prevRunes := []rune(previous)
	currRunes := []rune(current)
	maxLen := len(prevRunes)
	if len(currRunes) > maxLen {
		maxLen = len(currRunes)
	}
	if maxLen == 0 {
		return true
	}
	dist := levenshteinDistance(prevRunes, currRunes)
	similarity := 1 - (float64(dist) / float64(maxLen))
	return similarity >= threshold
}

func levenshteinDistance(a, b []rune) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}

	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}

	for i := 1; i <= len(a); i++ {
		curr := make([]int, len(b)+1)
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			deletion := prev[j] + 1
			insertion := curr[j-1] + 1
			substitution := prev[j-1] + cost
			curr[j] = minInt(deletion, insertion, substitution)
		}
		prev = curr
	}

	return prev[len(b)]
}

func minInt(a, b, c int) int {
	if a <= b && a <= c {
		return a
	}
	if b <= a && b <= c {
		return b
	}
	return c
}
