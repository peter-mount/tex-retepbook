package util

import (
	"os"
	"path/filepath"
	"strings"
)

func StripCWD(fileName string) string {
	p, _ := filepath.Abs(fileName)

	if pwd, err := os.Getwd(); err == nil {
		if strings.HasPrefix(p, pwd) {
			p = p[len(pwd):]
			if strings.HasPrefix(p, string(filepath.Separator)) {
				p = "." + p
			}
			return p
		}
	}

	return fileName
}
