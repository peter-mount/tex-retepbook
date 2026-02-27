package macros

import (
	"context"
	"github.com/peter-mount/retep/go/gendoc/document"
	synopsis2 "github.com/peter-mount/retep/go/gendoc/synopsis"
	"github.com/peter-mount/retep/go/gendoc/syntax"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"strings"
)

const (
	MacroDef            = "def"
	MacroLet            = "let"
	MacroNewCommand     = "newcommand"
	MacroNewCommandStar = "newcommand*"
	MacroNewCounter     = "newcounter"
	MacroNewCount       = "newcount"
	MacroNewIf          = "newif"
	MacroNewLength      = "newlength"
	MacroNewToggle      = "newtoggle"

	// MacroLabelPrefix label prefix for all macro definitions
	MacroLabelPrefix = "src:macro:def:"
)

var (
	macroDefName              int // Command src
	macroDefMacroNameUnbraced int // Macro or counter being defined
	macroDefMacroNameBraced   int // Command in brace
	macroDefOptional          int // macroDefOptionalAll but just the content inside [ ]
	macroDefComment           int // the content inside macroDefCommentAll
	macroRegDef               = regex.New().
		// Start of line with any whitespace
		StartOfLine().WhiteSpace().
		// Capture the command src
		Append(`\\`).
		OneOf(&macroDefName,
			MacroDef,
			MacroLet,
			MacroNewCommand, MacroNewCommandStar,
			MacroNewCounter, MacroNewCount,
			MacroNewIf,
			MacroNewLength,
			MacroNewToggle,
		).
		// macroName or {macroName}
		Group(nil).
		Group(&macroDefMacroNameUnbraced).Append(`\\[a-zA-Z@]+`).End().Append(`[\\ \t\{\[\#]?`).
		Or().
		//Brace(&macroDefMacroNameBraced).
		//Append(`\{`).Group(&macroDefMacroNameBraced).Append(`\\[a-zA-Z@]+`).End().Append(`\}`).
		Append(`\{`).Group(&macroDefMacroNameBraced).Append(`[^}]*`).End().Append(`\}`).
		End().
		// optional [...] box, e.g. \newcounter{src}[super counter]
		//OptionalSquare(&macroDefOptional).
		// Ignore rest of line
		//Append(`[^%]*`).
		// Capture the comment so we can include the documentation
		Comment(&macroDefComment).
		MustCompile()
)

func macroDefinition(ctx context.Context) error {
	state := state2.GetState(ctx)

	if state.IsBool(macroDisabledFlag) {
		return nil
	}

	match := state.FindStringSubmatch(macroRegDef)
	if match == nil {
		return nil
	}

	defName := match[macroDefName]
	macroName := match[macroDefMacroNameUnbraced]
	if macroName == "" {
		macroName = match[macroDefMacroNameBraced]
	}

	comment := match[macroDefComment]

	// Save the original trimmed line, newif & synopsis wipes it
	origLine := state.TrimmedLine

	idx := document.GetContent(ctx)
	idx.DefineMacro(macroName)

	macroLabel := util.LabelKey(MacroLabelPrefix, macroName)
	state.Set(util.MacroLabelKey, macroLabel)
	state.Set(synopsis2.MacroNameKey, macroName)

	b := builder.TeX()
	if err := b.WithEscape(
		syntax.HighlightEscaper(ctx),
		func(b builder.Builder) error {

			b.NL().Comment(macroName)

			switch defName {
			case MacroNewIf:
				// \newif's need more space as they are 3 macro definitions in one
				b.NeedSpace("25")
			}

			b = state.AddSection(b).AppendPlain(macroName).End()

			switch defName {
			case MacroDef,
				MacroNewCommand, MacroNewCommandStar,
				MacroNewCount,
				MacroNewToggle:
				b.
					Label(macroLabel).
					MacroIndex(macroName, util.IndexDefinition).
					Macro(comment)

			case MacroNewCounter:
				b.
					Label(macroLabel).
					CounterIndex(macroName, util.IndexDefinition).
					Macro(comment)
				if superCounter := match[macroDefOptional]; superCounter != "" {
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
				idx.DefineMacro(macroTrue)
				idx.DefineMacro(macroFalse)

				b.
					NL().
					Label(macroLabel).NL().
					MacroIndex(macroName, util.IndexDefinition).NL()

				// For some reason this blows up if handled whilst comment==""
				// When I mean blows up, pdflatex complains that it isn't luatex... that type of weird
				if comment != "" {
					// Name is automatically added
					s := synopsis2.NewSynopsis(macroName, state).
						Add(synopsis2.Description, comment)

					s.
						Add(synopsis2.Syntax, macroName+` true \fi`).
						Add(synopsis2.Syntax, macroName+` true \else false \fi`)

					// If we use macroTrue or macroFalse on the same line, then document the initial state.
					// Remember to use the latter of the two if both are on there for some reason.
					switch trueIdx, falseIdx := strings.LastIndex(state.TrimmedLine, macroTrue), strings.LastIndex(state.TrimmedLine, macroFalse); {
					case trueIdx > -1 && falseIdx < 0,
						trueIdx > -1 && falseIdx > -1 && trueIdx > falseIdx:
						s.Add(`note`, "The initial state is true.")

					case falseIdx > -1 && trueIdx < 0,
						trueIdx > -1 && falseIdx > -1 && trueIdx < falseIdx:
						s.Add(`note`, "The initial state is false.")
					}

					s.
						Add(synopsis2.Option, `{true} code to execute when true`).
						Add(synopsis2.Option, `{false} code to execute when false`).
						Add(synopsis2.SeeAlso, util.Join(" ", macroTrue, macroFalse))

					for _, e := range []struct {
						macro   string
						comment string
						other   string
					}{
						{macro: macroTrue, comment: "to true.", other: macroFalse},
						{macro: macroFalse, comment: "to false.", other: macroTrue},
					} {
						s2 := synopsis2.NewSynopsis(e.macro, state).
							Prefix(func(ctx context.Context) error {
								// Ensure we get the correct builder
								b2 := builder.GetBuilder(ctx)

								b2.NL().Comment(e.macro)

								state.
									SetSectionLevel(state2.MiniSec).
									AddSection(b2).
									AppendPlain(e.macro).End().NL().
									Label(util.LabelKey(MacroLabelPrefix, e.macro)).NL().
									MacroIndex(e.macro, util.IndexDefinition).NL()

								return nil
							}).
							Add(synopsis2.Description, util.Join(" ", "Set", macroName, e.comment)).
							Add(synopsis2.SeeAlso, util.Join(" ", macroName, e.other))

						s.Append(s2)
					}

					if err := s.RunWithBuilder(b, ctx); err != nil {
						return err
					}

					//b.Para().
					//	Append("The ").Macro(util.LaTeX).Space().MacroName(`\newif`).
					//	Append(` macro defines two additional macros to set the state:`).
					//	NewLine().
					//	// Setup to longest of the two then write the true
					//	Macro(util.OurDescSetup).Brace().Append(macroFalse).End().
					//	// Now the true macro
					//	Macro(util.OurDesc).Brace().Color(util.ProgramStatement).Append(macroTrue).End().
					//	Append("set it to true.").
					//	MacroIndex(macroTrue, see).
					//	NewLine().
					//	// Now the false macro
					//	Macro(util.OurDesc).Brace().Color(util.ProgramStatement).Append(macroFalse).End().
					//	Append("set it to false.").
					//	MacroIndex(macroFalse, see).
					//	NL()
				}

			case MacroNewLength:
				b.
					Label(macroLabel).
					LengthIndex(macroName, util.IndexDefinition).
					Macro(comment)

			default:
				b.
					Macro(comment)
			}

			return nil
		}); err != nil {
		return err
	}

	doc := document.GetDocument(ctx)
	doc.Write(ctx, b)

	// Include the original line in the listing
	doc.Listing(ctx, origLine)

	macroDisableNext(ctx)
	return state.Consume(ctx)
}
