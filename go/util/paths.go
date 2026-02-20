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

// StripCWDSlicer used with SliceStable to order based on a file path.
// Here it will order files under the current working directory first then absolute paths afterwards.
// In addition, this uses case-insensitive ordering.
func StripCWDSlicer(a, b string) bool {
	a, b = StripCWD(a), StripCWD(b)
	a, b = strings.ToLower(a), strings.ToLower(b)

	return a < b
}
