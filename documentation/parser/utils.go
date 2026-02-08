package parser

import (
	"math"
	"os"
	"path/filepath"
	"strings"
)

// HasPrefix returns if a starts with b but is longer than b
func HasPrefix(a, b string) bool {
	return strings.HasPrefix(a, b) && len(a) > len(b)
}

func Equals(a, b string) bool {
	return a == b
}

func IndexOf(s string, a ...string) int {
	idx := make([]int, len(a))
	for i, k := range a {
		idx[i] = strings.Index(s, k)
	}

	// Set m to be the minimum in idx
	m := math.MaxInt
	for _, i := range idx {
		if i > 0 && i < m {
			m = i
		}
	}
	return m
}

func Create(fileName string) (*os.File, error) {
	// create BuildDir if it doesn't exist
	destDir := filepath.Dir(fileName)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return nil, err
	}

	return os.Create(fileName)
}
