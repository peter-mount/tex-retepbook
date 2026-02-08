package parser

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

type RegexMacro struct {
	Name        string
	Regex       *regexp.Regexp
	MustContain string
}

func InitRegex(ctx context.Context) error {
	for _, s := range defaultRegexes {
		if err := RegisterRegex(s[0], s[1], s[2]); err != nil {
			panic(err)
		}
	}
	return nil
}

func RegisterRegex(name, pattern, mustContain string) error {
	reg, err := regexp.Compile(pattern)
	if err == nil {
		rm := &RegexMacro{Name: name, Regex: reg, MustContain: mustContain}
		regexMacros = append(regexMacros, rm)
		fmt.Printf("Regex: %q = %s\n", rm.Name, pattern)
	}
	return err
}
func (w *Writer) ParseRegex(pattern string) error {
	trimmed := strings.TrimSpace(pattern[len(RegexMacroPrefix):])
	a := strings.SplitN(trimmed, " ", 2)
	//if len(a) != 2 {
	//	return fmt.Errorf("%d: %s missing second arg", w.LineNo, RegexMacroPrefix)
	//}
	return RegisterRegex(a[0], a[1], "")
}

func (w *Writer) ScanRegex(line string) []string {
	var r []string
	for _, reg := range regexMacros {
		for _, matches := range reg.Regex.FindAllStringSubmatch(line, -1) {
			for _, m := range matches[1:] {
				found := true
				if reg.MustContain != "" {
					found = strings.ContainsAny(m, reg.MustContain)
				}
				if found {
					fmt.Println(reg.Name, m)
					r = append(r, fmt.Sprintf(`%s{%s}`, reg.Name, m))
				}
			}
		}
	}
	return r
}

func DeclareRegexMacroTask(ctx context.Context) error {
	trimmed := GetTrimmedLine(ctx)
	state := GetState(ctx)

	trimmed = strings.TrimSpace(trimmed[len(RegexMacroPrefix):])
	a := strings.SplitN(trimmed, " ", 2)
	if len(a) != 2 {
		return fmt.Errorf("%d: %s missing second arg", state.LineNo, RegexMacroPrefix)
	}
	return RegisterRegex(a[0], a[1], "")
}
