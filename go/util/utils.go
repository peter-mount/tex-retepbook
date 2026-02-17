package util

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

func StripComment(s string) string {
	// Now if it's just whitespace or a comment then blank it.
	if tl := strings.TrimSpace(s); tl == "" || tl[0] == '%' {
		s = ""
	}

	// Strip any comment still remaining from the line
	if idx := strings.IndexByte(s, '%'); idx > 0 && s[idx-1] != '\\' {
		// Note test for idx>0 not -1 as we need to test that the preceding char is not an escape.
		// Also, we know the line doesn't start with % as we've already tested & wiped the line
		// for that case
		s = s[:idx]
	}

	return s
}

func Join(sep string, s ...string) string {
	return strings.Join(s, sep)
}

// LabelKey converts ref into a label.
// Any \, /, @ or ! are transformed into :
// The label is guaranteed not to start with a :
// Prefix, if provided is prepended to the result with a : after it
func LabelKey(prefix, ref string) string {
	ref = ReplaceAllChars(ref, labelKeyDelimiters, labelKeyDelimiter)
	if prefix != "" {
		ref = Join(":", prefix, ref)
	}
	for strings.Contains(ref, "::") {
		ref = strings.ReplaceAll(ref, "::", ":")
	}
	ref = strings.Trim(ref, labelKeyDelimiter)
	return ref
}

const (
	labelKeyDelimiter  = ":"
	labelKeyDelimiters = `\/@!~`
)

// Split like strings.Split except it removes any elements that are "".
// If the slice is empty then one with a single "" element is returned.
func Split(s, sep string) []string {
	var r []string

	for _, e := range strings.Split(s, sep) {
		if e = strings.TrimSpace(e); e != "" {
			r = append(r, e)
		}
	}

	if r == nil {
		return []string{""}
	}
	return r
}

func ReplaceAllChars(s, chars, new string) string {
	for _, c := range chars {
		s = strings.ReplaceAll(s, string(c), new)
	}
	return s
}

// TexEscape escapes s so it has no reserved characters
func TexEscape(s string) string {
	for _, p := range escapeSequence {
		s = p.Replace(s)
	}
	return s
}

type texEscape struct {
	macro    string
	find     string
	replace  string
	noRepair bool // true then do not repair
}

func (te texEscape) Replace(s string) string {
	n := s

	if te.macro != "" {
		te.find = TextBackSlash + ` ` + te.macro
		te.replace = `\` + te.macro
	}

	// Look for "\textbackslash {" which is where we've escaped "\{" externally and revert it
	if !te.noRepair {
		n = strings.ReplaceAll(n, TextBackSlash+" "+te.find, te.find)
	}

	n = strings.ReplaceAll(n, te.find, te.replace)

	// If we have changed, and we have not disabled it,
	// revert if the replacement is prefixed with \
	// e.g. % -> \%, but \% needs to stay the same and not become \\%
	//if !te.noRepair && n != s {
	//	n = strings.ReplaceAll(s, `\`+te.replace, te.replace)
	//}

	return n
}

var (
	escapeSequence = []texEscape{
		{find: "\n", replace: `\\`},
		// Do \ first, so it doesn't break the following items
		{find: `\`, replace: TextBackSlash + ` `, noRepair: true},
		// Reserved characters
		{find: `#`, replace: `\#`},
		{find: `$`, replace: `\$`},
		{find: `%`, replace: `\%`},
		{find: `{`, replace: `\{`},
		{find: `}`, replace: `\}`},
		{find: `[`, replace: `\[`},
		{find: `]`, replace: `\]`},
		{find: `~`, replace: TextAsciiTilde + ` `},
		{find: `^`, replace: TextAsciiCircum + ` `},
		{find: `...`, replace: Dots + ` `},
		//
		{macro: `\\`},
		//
		{macro: `TeX`}, {macro: `LaTeX`},
		{macro: `eg`}, {macro: `etc`},
	}
)
