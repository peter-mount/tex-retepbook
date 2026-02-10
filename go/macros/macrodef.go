package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"regexp"
)

var (
	macroRegDef = regexp.MustCompile(`\\def(\\[a-zA-Z@]+)[\\{[# \t]?` + `[^%]*` + util.CommentPattern)
	macroDefCmd = `\\def`
)

func macroDefinition(ctx context.Context) error {
	state := state2.GetState(ctx)
	trimmed := state.TrimmedLine[len(macroDefCmd):]

	match := macroRegDef.FindStringSubmatch(trimmed)
	if match == nil {
		return nil
	}

	macroName, comment := match[1], match[3]

	doc := document.GetDocument(ctx)
	doc.Minisec(util.EscapeBackslash(macroName), comment)
	doc.Writeln(util.MacroIndex(macroName, util.IndexDefinition))

	return util.StopTask
}
