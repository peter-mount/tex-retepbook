package tex

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/index"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/task"
	"regexp"
)

// RetepColor parser rules for retep-color package
func RetepColor(a task.Task) task.Task {
	return a.Then(indexRetepColorDef)
}

func RetepColorPhase1(a task.Task) task.Task {
	return a.Then(func(ctx context.Context) error {
		index.GetIndex(ctx).
			AddDef(`\index{colours|see{retep-color}}`)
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
func indexRetepColorDef(ctx context.Context) error {
	state := state2.GetState(ctx)
	trimmed := state.TrimmedLine

	match := retepColorRegDef.FindStringSubmatch(trimmed)
	if match == nil {
		return nil
	}

	colorName, comment := match[2], match[7]

	b := builder.TeX()

	if comment != "" {
		b.MiniSec().Append(colorName).End().
			Append(comment).
			NL()
	}

	b.
		IndexMacro("colours", colorName, util.IndexDefinition).
		IndexMacro("", colorName, util.IndexDefinition).
		IndexMacro("", "retep-color!"+colorName, util.IndexDefinition)

	document.GetDocument(ctx).Writef("%s", b.Build())

	return nil
}
