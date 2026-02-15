package main

import (
	"fmt"
	"os"
)

var debugEnabled bool

func debugf(format string, args ...any) {
	if !debugEnabled {
		return
	}
	fmt.Fprintf(os.Stderr, "[debug] %s\n", fmt.Sprintf(format, args...))
}

func exitf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
