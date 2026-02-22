package logfile

import (
	"os"
	"strings"
)

func SkipFile(s string) bool {
	return strings.HasSuffix(s, ".mw") ||
		strings.HasSuffix(s, ".auxfile")
}

func IsFileValid(s string) bool {
	if SkipFile(s) {
		return false
	}

	fi, err := os.Stat(s)
	return err == nil && !fi.IsDir()
}
