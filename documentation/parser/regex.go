package parser

import (
	"fmt"
	"regexp"
	"strings"
)

type RegexMacro struct {
	Name  string
	Regex *regexp.Regexp
}

const (
	regexMacro = "%%REGEXMACRO "
)

var (
	regexMacros []*RegexMacro
)

func RegisterRegex(name, pattern string) error {
	reg, err := regexp.Compile(pattern)
	if err == nil {
		rm := &RegexMacro{Name: name, Regex: reg}
		regexMacros = append(regexMacros, rm)
		fmt.Printf("Regex: %q = %s\n", rm.Name, pattern)
	}
	return err
}
func (w *Writer) ParseRegex(pattern string) error {
	trimmed := strings.TrimSpace(pattern[len(regexMacro):])
	a := strings.SplitN(trimmed, " ", 2)
	if len(a) != 2 {
		return fmt.Errorf("%d: %s missing second arg", w.LineNo, regexMacro)
	}
	return RegisterRegex(a[0], a[1])
}

func (w *Writer) ScanRegex(line string) []string {
	var r []string
	for _, reg := range regexMacros {
		for _, m := range reg.Regex.FindAllStringSubmatch(line, -1) {
			if m[1] != "" {
				r = append(r, fmt.Sprintf(`\%s{%s}`, reg.Name, m[1]))
			}
		}
	}
	return r
}
