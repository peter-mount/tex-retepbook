package parser

import (
	"context"
	"regexp"
)

// RetepColor parser rules for retep-color package
func RetepColor(a Task) Task {
	return a
}

func RetepColorPhase1(a Task) Task {
	return a.Then(func(ctx context.Context) error {
		GetIndex(ctx).
			AddDef(`\index{colours|see{retep-color}}`)

		RegisterRegexImpl(&RegexMacro{Regex: retepColorRegDef, Impl: indexRetepColorDef})
		return nil
	})
}

var (
	// let/new/provide definition in retep-color's pgfkeys. After matching we get:
	//	0	Entire statement matched
	//	1	let, new or provide
	//	2	Colour being defined
	//	3	definition for let, colour space for new or provide
	//	4	new/provide only: element 4 but wrapped with { }
	//	5	new/provide only: definition
	retepColorRegDef = regexp.MustCompile(`(let|new|provide)[ \t]*=[ \t]*\{([^}]+)}\{([^}]+)}(\{([^}]+)})?`)
)

func indexRetepColorDef(s []string) string {
	return IndexMacro("", s[2], IndexDefinition) +
		IndexMacro("", "retep-color!"+s[2], IndexDefinition)
}
