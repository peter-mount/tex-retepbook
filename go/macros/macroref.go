package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/index"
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
	idx := index.GetIndex(ctx)

	b := builder.TeX()

	switch {
	case strings.HasPrefix(state.TrimmedLine, macroReferencePrefix):
		trimmed := state.TrimmedLine[len(macroReferencePrefix):]
		for _, macro := range strings.Split(trimmed, " ") {
			if macro = strings.TrimSpace(macro); macro != "" {
				b.MacroIndex(macro, "")
			}
		}

	default:
		trimmed := strings.TrimSpace(state.TrimmedLine[len(macroDefinitionPrefix):])
		state.Set(macroNameKey, trimmed)
		idx.DefineMacro(trimmed)

		state.AddSection(b).Append(trimmed).End().
			Label("src:macro:def:"+trimmed).
			MacroIndex(trimmed, util.IndexDefinition)
	}

	if !idx.IsPhase1() {
		document.GetDocument(ctx).Write(b)
	}

	return nil
}
