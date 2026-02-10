package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"strings"
)

const (
	macroReferencePrefix       = "%%REFMACRO "
	environmentReferencePrefix = "%%REFENVIRONMENT "
)

func macroReference(ctx context.Context) error {
	state := state2.GetState(ctx)
	trimmed := state.TrimmedLine[len(macroReferencePrefix):]

	doc := document.GetDocument(ctx)

	for _, macro := range strings.Split(trimmed, " ") {
		macro = strings.TrimSpace(macro)
		if macro != "" {
			idx := util.MacroIndex(macro, "")
			if idx != "" {
				doc.Writeln(idx)
			}
		}
	}

	return nil
}

func environmentReference(ctx context.Context) error {
	state := state2.GetState(ctx)
	trimmed := state.TrimmedLine[len(environmentReferencePrefix):]

	s := strings.SplitN(trimmed, " ", 2)

	macro := strings.TrimSpace(s[0])

	reference := ""
	if len(s) > 1 {
		reference = strings.ToLower(s[1])
	}

	doc := document.GetDocument(ctx)

	if macro != "" {
		idx := util.EnvironmentIndex(macro, reference) +
			util.MacroIndex(macro, reference)
		if idx != "" {
			doc.Writeln(idx)
		}
	}

	return nil
}
