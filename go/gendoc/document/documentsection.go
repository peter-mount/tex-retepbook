package document

import (
	"context"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"strings"
)

var (
	pSection     int
	pTitle       int
	sectionRegex = regex.New().
		//
		StartOfLine().
		Append("%%").
		OneOf(&pSection,
			"SECTION", "SUBSECTION", "SUBSUBSECTION",
			"PARAGRAPH", "SUBPARAGRAPH",
			"MINISEC",
			"CLEARPAGE",
		).
		// Optional title
		OptionalGroup(nil).
		Append(" ").WhiteSpace().
		Group(&pTitle).Append(`.+`).End().
		End().
		//
		WhiteSpace().EndOfLine().
		MustCompile()
)

func documentSectionCmd(ctx context.Context) error {
	// This splits "%SECTION my title" into ["%%SECTION","my title"]
	state := state.GetState(ctx)

	match := sectionRegex.FindStringSubmatch(state.TrimmedLine)
	if match == nil {
		return nil
	}

	cmd, title := strings.ToLower(match[pSection]), match[pTitle]

	b := builder.TeX()

	doc := GetDocument(ctx)

	switch cmd {
	// Expose macros
	case "clearpage":
		b.ClearPage()

	// Section commands
	case "section", "subsection", "subsubsection",
		"paragraph", "subparagraph",
		"minisec":
		doc.FirstSection(ctx)
		b.SectionType(cmd).Append(title).End()
		state.SetSectionLevel(cmd)

	default:
		return state.Errorf("unsupported doc command %q", state.TrimmedLine)
	}

	doc.Write(ctx, b)

	return task.StopTask
}

// Section writes \clearpagefit\macro{title} to the document.
// Usually used for document sectioning commands.
//
// This will ensure the document is in wide mode.
func (w *Document) Section(ctx context.Context, macro, title string) {
	w.FirstSection(ctx)

	if macro[0] != '\\' {
		macro = `\` + macro
	}
	w.Write(ctx, builder.TeX().
		NeedSpace(macro).
		Macro(macro).Brace().Append(title).End())

}
