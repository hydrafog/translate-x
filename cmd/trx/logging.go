package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var (
	debugEnabled bool
	debugFile    *os.File
	debugMu      sync.Mutex
)

func initDebugLog() {
	dir := filepath.Join(os.TempDir(), "trx")
	_ = os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, "debug.log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		
		debugEnabled = false
		return
	}
	debugFile = f
	fmt.Fprintf(os.Stderr, "debug log: %s\n", path)
}

func closeDebugLog() {
	if debugFile != nil {
		debugFile.Close()
	}
}

func debugf(format string, args ...any) {
	if !debugEnabled || debugFile == nil {
		return
	}
	debugMu.Lock()
	fmt.Fprintf(debugFile, "[debug] %s\n", fmt.Sprintf(format, args...))
	debugMu.Unlock()
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
