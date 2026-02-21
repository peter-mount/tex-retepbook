package util

import (
	"os"
	"path/filepath"
	"strings"
)

func StripCWD(fileName string) string {
	if fileName != "" {
		fileName, _ = filepath.Abs(fileName)

		if pwd, err := os.Getwd(); err == nil {
			if strings.HasPrefix(fileName, pwd) {
				fileName = fileName[len(pwd):]
				if strings.HasPrefix(fileName, string(filepath.Separator)) {
					fileName = "." + fileName
				}
			}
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

// ReplaceExt replaces the file extension.
// ext must start with a dot.
func ReplaceExt(p, ext string) string {
	return filepath.Join(
		filepath.Dir(p),
		strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))+ext)
}
