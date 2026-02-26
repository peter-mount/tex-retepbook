package macros

import (
	"context"
	"github.com/peter-mount/retep/go/gendoc/document"
	"github.com/peter-mount/retep/go/gendoc/synopsis"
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
	idx := document.GetContent(ctx)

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
		state.Set(synopsis.MacroNameKey, trimmed)
		state.Set(util.MacroLabelKey, util.LabelKey(MacroLabelPrefix, trimmed))
		idx.DefineMacro(trimmed)

		state.AddSection(b).Append(trimmed).End().
			Label("src:macro:def:"+trimmed).
			MacroIndex(trimmed, util.IndexDefinition)
	}

	document.GetDocument(ctx).Write(ctx, b)

	return nil
}
