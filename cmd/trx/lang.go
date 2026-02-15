package main

import (
	"errors"
	"fmt"
	"strings"
)

func parsePair(pair string) (string, string, error) {
	parts := strings.Split(strings.TrimSpace(pair), ":")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid --pair format: %q (expected src:dst)", pair)
	}

	src := strings.ToLower(strings.TrimSpace(parts[0]))
	dst := strings.ToLower(strings.TrimSpace(parts[1]))
	if _, ok := supportedLangs[src]; !ok {
		return "", "", fmt.Errorf("unsupported source language: %s", src)
	}
	if _, ok := supportedLangs[dst]; !ok {
		return "", "", fmt.Errorf("unsupported destination language: %s", dst)
	}
	if src == dst {
		return "", "", errors.New("source and destination must be different")
	}
	return src, dst, nil
}
