package util

import (
	"os"
	"path/filepath"
	"strings"
)

// AbsPath returns filepath.Abs(fileName) or the original fileName if Abs returned an error
func AbsPath(fileName string) string {
	if p, err := filepath.Abs(fileName); err == nil {
		return p
	}
	return fileName
}

// StripCWD returns fileName as either an absolute path or relative to the current working directory.
func StripCWD(fileName string) string {
	if fileName != "" {
		fileName = AbsPath(fileName)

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
