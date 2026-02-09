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
	Impl        func(m []string) string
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
		RegisterRegexImpl(
			&RegexMacro{Name: name, Regex: reg, MustContain: mustContain},
		)
	}
	return err
}

func RegisterRegexImpl(rm *RegexMacro) {
	regexMacros = append(regexMacros, rm)
}

func ScanRegex(line string) []string {
	var r []string
	for _, reg := range regexMacros {
		for _, matches := range reg.Regex.FindAllStringSubmatch(line, -1) {
			if reg.Impl == nil {
				for _, m := range matches[1:] {
					if reg.MustContain == "" || strings.ContainsAny(m, reg.MustContain) {
						r = append(r, fmt.Sprintf(`%s{%s}`, reg.Name, m))
					}
				}
			} else {
				r = append(r, reg.Impl(matches))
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
