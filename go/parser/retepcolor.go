package parser

import (
	"context"
	"regexp"
	"strings"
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
	//  6	Any comment
	//	7	Comment text minus % prefix
	retepColorRegDef = regexp.MustCompile(`(let|new|provide)` + WhiteSpacePattern + `=` + WhiteSpacePattern + BraceCapturePattern + BraceCapturePattern + OptionalBraceCapturePattern + CommentPattern)
)

// Whilst formatting the index, if the line being matched has a comment, e.g. Non-whitespace characters after the %
// then strip it out of the source and use it as a minisec section
func indexRetepColorDef(ctx context.Context, s []string) string {
	colorName, comment := s[2], s[7]
	if comment != "" {
		doc := GetDocument(ctx)
		doc.Minisec(colorName, comment)

		// Strip comment out of listing
		state := GetState(ctx)
		state.RawLine = strings.TrimSuffix(state.RawLine, s[6])
	}
	return IndexMacro("", colorName, IndexDefinition) +
		IndexMacro("", "retep-color!"+colorName, IndexDefinition)
}
