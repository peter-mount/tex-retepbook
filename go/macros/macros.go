package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/regex"
	"github.com/peter-mount/retep/go/util"
	"regexp"
	"strings"
)

var (
	macroPubRegDef  = regexp.MustCompile(`\\def(\\[a-zA-Z]+)[\\{[# \t]?` + `[^%]*` + util.CommentPattern)
	macroPrivRegDef = regexp.MustCompile(`\\def(\\[a-zA-Z@]+)[\\{[# \t]?` + `[^%]*` + util.CommentPattern)
	refMacroDef     = regexp.MustCompile(`%%REFMACRO ` + util.BraceCapturePattern + `+`)
)

func MacroDefinitionsPhase1(a util.Task) util.Task {
	return a.Then(func(_ context.Context) error {
		regex.RegisterRegexImpl(&regex.RegexMacro{Regex: macroPrivRegDef, Impl: macroDefinition, MustContain: "@"})
		regex.RegisterRegexImpl(&regex.RegexMacro{Regex: macroPubRegDef, Impl: macroDefinition})
		regex.RegisterRegexImpl(&regex.RegexMacro{Regex: refMacroDef, Impl: macroReference})
		return nil
	})
}

func macroDefinition(ctx context.Context, s []string) string {
	macroName, comment := s[1], s[3]
	if comment != "" {
		doc := document.GetDocument(ctx)
		doc.Minisec(util.EscapeBackslash(macroName), comment)
	}

	return macroIndexDefinition(ctx, s[1], util.IndexDefinition)
}

func macroReference(ctx context.Context, s []string) string {
	var r []string

	for _, macro := range s[1:] {
		idx := macroIndexDefinition(ctx, macro, "")
		if idx != "" {
			r = append(r, idx)
		}
	}

	return strings.Join(r, "")
}

func macroIndexDefinition(_ context.Context, macroName, reference string) string {
	// Determine which index this goes under
	isPublic := true
	titleStyle := ""
	if strings.Contains(macroName, "@") {
		// private macros (those with @) are emphasized.
		// NB: IndexMacro2 will add the trailing }
		titleStyle = `\emph{`
		isPublic = false
	}

	var r []string

	// Only public macros go into the main index to remove clutter
	if isPublic {
		r = append(r, util.IndexMacro2("", macroName, titleStyle, reference))
	}

	// All go into the macros index
	r = append(r, util.IndexMacro2("macros", macroName, titleStyle, reference))

	return strings.Join(r, "")
}
