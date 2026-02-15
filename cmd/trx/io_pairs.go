package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func loadSourceTextsFromFile(path, srcCode string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var blocks []string
	var current []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			if len(current) > 0 {
				blocks = append(blocks, strings.Join(current, "\n"))
				current = nil
			}
			continue
		}
		current = append(current, line)
	}
	
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(current) > 0 {
		blocks = append(blocks, strings.Join(current, "\n"))
	}

	prefix := strings.ToUpper(srcCode) + ":"
	out := make([]string, 0, len(blocks))
	for _, block := range blocks {
		trimmed := strings.TrimSpace(block)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(strings.ToUpper(trimmed), prefix) {
			trimmed = strings.TrimSpace(trimmed[len(prefix):])
		}
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out, nil
}

func extractFinalTranslation(response, dstCode, dstName string) string {
	lines := strings.Split(strings.ReplaceAll(response, "\r\n", "\n"), "\n")
	dstLower := strings.ToLower(dstName)

	targetHeader := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)

		if strings.Contains(lower, "**target") || strings.Contains(lower, "target language") ||
			(strings.HasPrefix(lower, "**"+dstLower) && !strings.Contains(lower, "**analysis")) {
			targetHeader = true
			continue
		}

		if targetHeader {
			if strings.HasPrefix(trimmed, ">") {
				return strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))
			}

			if strings.HasPrefix(trimmed, "**") && strings.HasSuffix(trimmed, "**") {
				break
			}

			if trimmed == "" {
				continue
			}
		}
	}

	return ""
}

func extractCleanSource(response, srcName string) string {
	lines := strings.Split(strings.ReplaceAll(response, "\r\n", "\n"), "\n")
	srcLower := strings.ToLower(srcName)

	sourceHeader := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)

		if strings.Contains(lower, "**source") || strings.Contains(lower, "source language") ||
			(strings.HasPrefix(lower, "**"+srcLower) && !strings.Contains(lower, "**analysis")) {
			sourceHeader = true
			continue
		}

		if sourceHeader {
			if strings.HasPrefix(trimmed, ">") {
				return strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))
			}
			if strings.HasPrefix(trimmed, "**") && strings.HasSuffix(trimmed, "**") {
				break
			}
		}
	}
	return ""
}

func appendTranslationPair(outPath, srcCode, dstCode, sourceText, translatedText string) error {
	f, err := os.OpenFile(outPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	srcLine := strings.ToUpper(srcCode) + ": " + collapseWhitespace(sourceText)
	dstLine := strings.ToUpper(dstCode) + ": " + collapseWhitespace(translatedText)
	_, err = fmt.Fprintf(f, "%s\n%s\n\n", srcLine, dstLine)
	return err
}

func collapseWhitespace(s string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
}
