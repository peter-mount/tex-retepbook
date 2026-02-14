package document

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"strings"
)

func documentSectionCmd(ctx context.Context) error {
	// This splits "%SECTION my title" into ["%%SECTION","my title"]
	state := state.GetState(ctx)
	s := strings.SplitN(state.TrimmedLine, " ", 2)

	doc := GetDocument(ctx)

	cmd := strings.ToLower(s[0][2:])

	switch cmd {
	// Expose macros
	case "clearpage":
		doc.Writeln(`\` + cmd)

	// Section commands
	case "section", "subsection", "subsubsection",
		"paragraph", "subparagraph",
		"minisec":
		doc.Section(cmd, strings.TrimSpace(s[1]))

	default:
		return fmt.Errorf("unsupported doc command %d: %q",
			state.LineNo,
			state.TrimmedLine)
	}

	return nil
}

// Section writes \clearpagefit\macro{title} to the document.
// Usually used for document sectioning commands.
//
// This will ensure the document is in wide mode.
func (w *Document) Section(macro, title string) {
	w.FirstSection()

	// needSpace number of lines remaining before we should start a new page.
	needSpace := 15
	// Reduce for these as they tend not to need the space
	if util.In(macro, "paragraph", "subparagraph", "minisec") {
		needSpace = 10
	}
	w.Write(builder.TeX().
		Macro(util.NeedSpace).Brace().AppendN(needSpace).Macro(util.BaselineSkip).End().
		Macro(`\` + macro).Brace().Append(title).End())
}
