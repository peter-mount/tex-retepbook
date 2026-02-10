package tex

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/index"
	"github.com/peter-mount/retep/go/regex"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"regexp"
	"strings"
)

// RetepColor parser rules for retep-color package
func RetepColor(a util.Task) util.Task {
	return a
}

func RetepColorPhase1(a util.Task) util.Task {
	return a.Then(func(ctx context.Context) error {
		index.GetIndex(ctx).
			AddDef(`\index{colours|see{retep-color}}`)

		regex.RegisterRegexImpl(&regex.RegexMacro{Regex: retepColorRegDef, Impl: indexRetepColorDef})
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
	retepColorRegDef = regexp.MustCompile(`(let|new|provide)` + util.WhiteSpacePattern + `=` + util.WhiteSpacePattern + util.BraceCapturePattern + util.BraceCapturePattern + util.OptionalBraceCapturePattern + util.CommentPattern)
)

// Whilst formatting the index, if the line being matched has a comment, e.g. Non-whitespace characters after the %
// then strip it out of the source and use it as a minisec section
func indexRetepColorDef(ctx context.Context, s []string) string {
	colorName, comment := s[2], s[7]
	if comment != "" {
		doc := document.GetDocument(ctx)
		doc.Minisec(colorName, comment)

		// Strip comment out of listing
		state := state2.GetState(ctx)
		state.RawLine = strings.TrimSuffix(state.RawLine, s[6])
	}
	return util.IndexMacro("", colorName, util.IndexDefinition) +
		util.IndexMacro("", "retep-color!"+colorName, util.IndexDefinition)
}
