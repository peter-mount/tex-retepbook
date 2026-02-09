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

// In returns true if s is one of the provided options
func In(s string, options ...string) bool {
	for _, opt := range options {
		if s == opt {
			return true
		}
	}
	return false
}

func Create(fileName string) (*os.File, error) {
	// create BuildDir if it doesn't exist
	destDir := filepath.Dir(fileName)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return nil, err
	}

	return os.Create(fileName)
}

func SplitLines(lines []string) []string {
	var r []string
	for _, line := range lines {
		r = append(r, strings.Split(line, "\n")...)
	}
	return r
}

func CountLeadingSpace(s string) int {
	for i, c := range s {
		switch c {
		case '\t', '\n', '\v', '\f', '\r', ' ', 0x85, 0xA0:
			continue
		default:
			return i
		}
	}
	// If we got here then the string is all spaces
	return len(s)
}

func ExpandTabs(s string, tab int) string {
	var r []rune
	p := 0
	for _, c := range s {
		switch c {
		case '\t':
			for i := 4 - (p % 4); i > 0; i-- {
				r = append(r, ' ')
			}

		case '\n', '\f', '\r':
			r = append(r, c)
			p = 0

		default:
			r = append(r, c)
			p++
		}
	}

	return string(r)
}
