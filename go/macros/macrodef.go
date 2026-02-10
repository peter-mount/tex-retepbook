package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/util"
	"regexp"
)

var (
	macroPubRegDef  = regexp.MustCompile(`\\def(\\[a-zA-Z]+)[\\{[# \t]?` + `[^%]*` + util.CommentPattern)
	macroPrivRegDef = regexp.MustCompile(`\\def(\\[a-zA-Z@]+)[\\{[# \t]?` + `[^%]*` + util.CommentPattern)
)

func macroDefinition(ctx context.Context, s []string) string {
	macroName, comment := s[1], s[3]
	if comment != "" {
		doc := document.GetDocument(ctx)
		doc.Minisec(util.EscapeBackslash(macroName), comment)
	}

	return util.MacroIndex(ctx, s[1], util.IndexDefinition)
}
