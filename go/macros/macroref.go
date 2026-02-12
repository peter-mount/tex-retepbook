package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"strings"
)

const (
	macroReferencePrefix  = "%%REFMACRO "
	macroDefinitionPrefix = "%%DEFMACRO "
)

func macroReference(ctx context.Context) error {
	state := state2.GetState(ctx)
	trimmed := state.TrimmedLine[len(macroReferencePrefix):]

	reference := ""
	if strings.HasPrefix(state.TrimmedLine, macroDefinitionPrefix) {
		reference = util.IndexDefinition
	}

	b := builder.TeX()

	for _, macro := range strings.Split(trimmed, " ") {
		macro = strings.TrimSpace(macro)
		if macro != "" {
			b.MacroIndex(macro, reference)
		}
	}

	document.GetDocument(ctx).Writef("%s", b.Build())

	return nil
}
