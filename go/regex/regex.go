package regex

import (
	"context"
	"fmt"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"regexp"
	"strings"
)

type RegexMacro struct {
	Name        string
	Regex       *regexp.Regexp
	MustContain string
	Impl        func(context.Context, []string) string
}

var (
	regexMacros []*RegexMacro
)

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

func ScanRegex(ctx context.Context, line string) []string {
	var r []string
	for _, reg := range regexMacros {
		for _, matches := range reg.Regex.FindAllStringSubmatch(line, -1) {
			if reg.MustContain == "" ||
				(len(matches) > 1 && strings.ContainsAny(matches[1], reg.MustContain)) {
				if reg.Impl != nil {
					s := reg.Impl(ctx, matches)
					if s != "" {
						r = append(r, s)
					}
				} else {
					for _, m := range matches[1:] {
						r = append(r, fmt.Sprintf(`%s{%s}`, reg.Name, m))
					}
				}
			}
		}
	}
	return r
}

func DeclareRegexMacroTask(ctx context.Context) error {
	state := state2.GetState(ctx)
	trimmed := state.TrimmedLine

	trimmed = strings.TrimSpace(trimmed[len(util.RegexMacroPrefix):])
	a := strings.SplitN(trimmed, " ", 2)
	if len(a) != 2 {
		return fmt.Errorf("%d: %s missing second arg", state.LineNo, util.RegexMacroPrefix)
	}
	return RegisterRegex(a[0], a[1], "")
}
