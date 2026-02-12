package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"regexp"
)

const (
	MacroDef        = "def"
	MacroNewCounter = "newcounter"
	MacroNewCount   = "newcount"
	MacroNewIf      = "newif"
	MacroNewLength  = "newlength"
)

const (
	// Capture group id's for macroRegDef below
	macroDefAll         = iota // Capture all
	macroDefName               // Command name
	macroDefMacroName          // Macro or counter being defined
	macroDefOptionalAll        // Capture [optional]
	macroDefOptional           // macroDefOptionalAll but just the content inside [ ]
	macroDefCommentAll         // comment all
	macroDefComment            // the content inside macroDefCommentAll
)

var (
	macroRegDef = regexp.MustCompile(
		util.Join("",
			// Start of line with any whitespace
			`^`+util.WhiteSpacePattern,
			// Capture the command name
			`\\(`,
			// Command names.
			// If words start the same put the longest first, e.g. newcounter, newcount
			// Otherwise order doesn't matter
			util.Join("|",
				MacroDef,
				MacroNewCounter,
				MacroNewCount,
				MacroNewIf,
				MacroNewLength,
			),
			`)`,
			// macroName
			`(\\[a-zA-Z@]+)[\\{[# \t]?`,
			// optional [...] box, e.g. \newcounter{name}[super counter]
			`(`+util.SquareCapturePattern+`)?`,
			// Ignore rest of line
			`[^%]*`,
			// Capture the comment so we can include the documentation
			util.CommentPattern,
		))
)

func macroDefinition(ctx context.Context) error {
	state := state2.GetState(ctx)
	trimmed := state.TrimmedLine

	match := macroRegDef.FindStringSubmatch(trimmed)
	if match == nil {
		return nil
	}

	defName := match[macroDefName]
	macroName := match[macroDefMacroName]
	comment := match[macroDefComment]

	b := builder.TeX()

	doc := document.GetDocument(ctx)
	doc.Minisec(util.EscapeBackslash(macroName), comment)

	switch defName {
	case MacroDef:
		b.MacroIndex(macroName, util.IndexDefinition)

	case MacroNewCount:
		b.CounterIndex(macroName, util.IndexDefinition)

	case MacroNewCounter:
		b.CounterIndex(macroName, util.IndexDefinition)
		superCounter := match[macroDefOptional]
		if superCounter != "" {
			b.Append(`Whenever the counter`).
				MacroName(superCounter).
				Append(` is reset to incremented then this counter will be reset to zero.`).
				CounterIndex(superCounter, "")
		}

	case MacroNewIf:
		// \newif\ifMyMacro also defines MyMacrotrue and MyMacrofalse so add those to the reference and comment about them
		// strip \if and get the true and false macros
		prefix := `\` + macroName[3:]
		macroTrue, macroFalse := prefix+"true", prefix+"false"
		see := `see{` + util.EscapeBackslash(macroName) + `}`
		b.MacroIndex(macroName, util.IndexDefinition).
			Para().
			Append("The ").
			MacroName(`\newif`).
			Append(`macro defines two additional macros to set the if's state:`).
			NewLine().
			// Setup to longest of the two then write the true
			Macro(`\retepSimpleDescSetup`).Brace().Append(macroFalse).End().
			// Now the true macro
			Macro(`\retepSimpleDesc`).Brace().Color("paragraphcolor").Append(macroTrue).End().
			Append("set the if to it's true state.").
			MacroIndex(macroTrue, see).
			NewLine().
			// Now the false macro
			Macro(`\retepSimpleDesc`).Brace().Color("paragraphcolor").Append(macroFalse).End().
			Append(" set the if to it's false state.").
			MacroIndex(macroFalse, see).
			NL()

	case MacroNewLength:
		b.LengthIndex(macroName, util.IndexDefinition)
	}

	doc.Writeln(b.Build())

	return util.StopTask
}
