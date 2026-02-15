package tex

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/index"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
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
	//pColorInComment  int // in comment
	pColorMacroName  int // let, new or provide
	pColorName       int // colour being defined
	pColorSpec       int // definition for let, colour space for new or defined
	pColorDef        int // "" for let, colour definition for new or defined
	pColorComment    int // comment
	retepColorRegDef = regex.New().
		//NotInComment(&pColorInComment).
		StartOfLine().WhiteSpace().
		OneOf(&pColorMacroName, `let`, `new`, `provide`).
		WhiteSpace().Append(`=`).WhiteSpace().
		Brace(&pColorName).
		Brace(&pColorSpec).
		OptionalBrace(&pColorDef).
		Comment(&pColorComment).
		MustCompile()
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

	colorName, comment := match[pColorName], match[pColorComment]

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

	document.GetDocument(ctx).Write(b)

	return nil
}
