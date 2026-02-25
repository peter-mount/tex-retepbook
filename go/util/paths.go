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

var (
	fileExistCache        map[string]bool // Cache if file exists or not
	fileExistCacheHistory []string        // Keys in sequence, used to prune entries over time
)

const (
	fileExistCacheHistorySize = 100
)

func init() {
	fileExistCache = make(map[string]bool)
}

// FileExist returns true if the file exists.
// This utilizes a cache to improve performance but for this application this is fine as files in this cache
// were created by either TeX or the author previously and not during the applications run.
func FileExist(s string) bool {
	s = AbsPath(s)
	// Check cache
	ret, exists := fileExistCache[s]
	if !exists {
		_, err := os.Stat(s)
		ret = err == nil
		fileExistCache[s] = ret
		fileExistCacheHistory = append(fileExistCacheHistory, s)
	}

	// Expire old entries
	for len(fileExistCacheHistory) > fileExistCacheHistorySize {
		delete(fileExistCache, fileExistCacheHistory[0])
		fileExistCacheHistory = fileExistCacheHistory[1:]
	}
	return ret
}
