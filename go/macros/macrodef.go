package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/task"
	"regexp"
	"strings"
)

const (
	MacroDef            = "def"
	MacroNewCommand     = "newcommand"
	MacroNewCommandStar = "newcommand+"
	MacroNewCounter     = "newcounter"
	MacroNewCount       = "newcount"
	MacroNewIf          = "newif"
	MacroNewLength      = "newlength"
)

const (
	// Capture group id's for macroRegDef below
	macroDefAll               = iota // Capture all
	macroDefName                     // Command name
	macroDefMacroNameWrapper         // Capture macro wrapper
	macroDefMacroNameUnbraced        // Macro or counter being defined
	macroDefMacroNameBraced          // Command in brace
	macroDefOptionalAll              // Capture [optional]
	macroDefOptional                 // macroDefOptionalAll but just the content inside [ ]
	macroDefCommentAll               // comment all
	macroDefComment                  // the content inside macroDefCommentAll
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
			// macroName or {macroName}
			`((\\[a-zA-Z@]+)[\\{[# \t]?|(\{\\[a-zA-Z@]+\}))`,
			// optional [...] box, e.g. \newcounter{name}[super counter]
			`(`+util.SquareCapturePattern+`)?`,
			// Ignore rest of line
			`[^%]*`,
			// Capture the comment so we can include the documentation
			util.CommentPattern,
		))
)

func macroDefinition(ctx context.Context) error {
	doc := document.GetDocument(ctx)
	state := state2.GetState(ctx)

	if state.IsBool(macroDisabledFlag) {
		return nil
	}

	trimmed := state.TrimmedLine

	match := macroRegDef.FindStringSubmatch(trimmed)
	if match == nil {
		return nil
	}

	defName := match[macroDefName]
	macroName := match[macroDefMacroNameUnbraced]
	if macroName == "" {
		macroName = match[macroDefMacroNameBraced]
	}

	b := builder.TeX().
		MiniSec().Append(macroName).End()

	if comment := match[macroDefComment]; comment != "" {
		b.Append(comment)
	}

	switch defName {
	case MacroDef, MacroNewCommand, MacroNewCommandStar:
		b.
			Label("src:macro:def:"+macroName).
			MacroIndex(macroName, util.IndexDefinition)

	case MacroNewCount:
		b.
			Label("src:counter:def:"+macroName).
			CounterIndex(macroName, util.IndexDefinition)

	case MacroNewCounter:
		b.
			Label("src:counter:def:"+macroName).
			CounterIndex(macroName, util.IndexDefinition)
		if superCounter := match[macroDefOptional]; superCounter != "" {
			b.Append(`Whenever the counter`).
				MacroName(superCounter).
				Append(` is reset to incremented then this counter will be reset to zero.`).
				CounterIndex(superCounter, "")
		}

	case MacroNewIf:
		b.
			Label("src:if:def:"+macroName).
			MacroIndex(macroName, util.IndexDefinition)

		// \newif\ifMyMacro also defines MyMacrotrue and MyMacrofalse so add those to the reference and comment about them
		// strip \if and get the true and false macros
		prefix := `\` + macroName[3:]
		macroTrue, macroFalse := prefix+"true", prefix+"false"

		// If we use macroTrue or macroFalse on the same line, then document the initial state.
		// Remember to use the latter of the two if both are on there for some reason.
		switch trueIdx, falseIdx := strings.LastIndex(trimmed, macroTrue), strings.LastIndex(trimmed, macroFalse); {
		case trueIdx > -1 && falseIdx < 0,
			trueIdx > -1 && falseIdx > -1 && trueIdx > falseIdx:
			b.Para().Append("The initial state is true.")

		case falseIdx > -1 && trueIdx < 0,
			trueIdx > -1 && falseIdx > -1 && trueIdx < falseIdx:
			b.Para().Append("The initial state is false.")
		}

		see := `see{` + util.TexEscape(macroName) + `}`
		b.Para().
			Append("The ").Macro(util.LaTeX).Space().MacroName(`\newif`).
			Append(` macro defines two additional macros to set the state:`).
			NewLine().
			// Setup to longest of the two then write the true
			Macro(util.OurDescSetup).Brace().Append(macroFalse).End().
			// Now the true macro
			Macro(util.OurDesc).Brace().Color(util.ParagraphColor).Append(macroTrue).End().
			Append("set it to true.").
			MacroIndex(macroTrue, see).
			NewLine().
			// Now the false macro
			Macro(util.OurDesc).Brace().Color(util.ParagraphColor).Append(macroFalse).End().
			Append("set it to false.").
			MacroIndex(macroFalse, see).
			NL()

	case MacroNewLength:
		b.
			Label("src:length:def:"+macroName).
			LengthIndex(macroName, util.IndexDefinition)
	}

	doc.Writeln(b.Build())

	macroDisableNext(ctx)
	return task.StopTask
}
