package document

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/state"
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
