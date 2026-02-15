package main

import (
	"bufio"
	"os"
	"strings"
)

const appName = "trx"
const appTmpDirName = "trx"

var supportedLangs = map[string]string{
	"en": "English",
	"fr": "French",
	"ro": "Romanian",
	"ja": "Japanese",
	"de": "German",
	"es": "Spanish",
	"it": "Italiano",
	"pt": "Portuguese",
	"nl": "Dutch",
	"ru": "Russian",
	"zh": "Chinese",
	"ko": "Korean",
}

var ocrLangMap = map[string]string{
	"en": "eng",
	"fr": "fra",
	"ro": "ron",
	"ja": "jpn",
	"de": "deu",
	"es": "spa",
	"it": "ita",
	"pt": "por",
	"nl": "nld",
	"ru": "rus",
	"zh": "chi_sim",
	"ko": "kor",
}

func loadEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return 
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.Index(line, "=")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}
