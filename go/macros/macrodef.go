package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"regexp"
	"strings"
)

var (
	macroRegDef = regexp.MustCompile(`^` + util.WhiteSpacePattern + `\\(def|newif|newlength)(\\[a-zA-Z@]+)[\\{[# \t]?` + `[^%]*` + util.CommentPattern)
)

func macroDefinition(ctx context.Context) error {
	state := state2.GetState(ctx)
	trimmed := state.TrimmedLine

	match := macroRegDef.FindStringSubmatch(trimmed)
	if match == nil {
		return nil
	}

	defName, macroName, comment := match[1], match[2], match[4]

	var r []string

	doc := document.GetDocument(ctx)
	doc.Minisec(util.EscapeBackslash(macroName), comment)

	switch defName {
	case "def":
		r = append(r, util.MacroIndex(macroName, util.IndexDefinition))

	case "newif":
		// \newif\ifMyMacro also defines MyMacrotrue and MyMacrofalse so add those to the reference and comment about them
		// strip \if and get the true and false macros
		prefix := `\` + macroName[3:]
		macroTrue, macroFalse := prefix+"true", prefix+"false"
		see := `see{` + util.EscapeBackslash(macroName) + `}`
		r = append(r,
			util.MacroIndex(macroName, util.IndexDefinition),
			"\n\nThe \\textbf{\\newif} macro defines two additional macros to set the if's state:\\\\",
			// Setup to longest of the two then write the true
			`\retepSimpleDescSetup{`+util.EscapeBackslash(macroFalse)+`}`,
			// Now the true macro
			`\retepSimpleDesc{\color{paragraphcolor}`+util.EscapeBackslash(macroTrue)+"} set the if to it's true state."+util.MacroIndex(macroTrue, see)+`\\`,
			// Now the false macro
			`\retepSimpleDesc{\color{paragraphcolor}`+util.EscapeBackslash(macroFalse)+"} set the if to it's false state."+util.MacroIndex(macroFalse, see),
			"\n",
		)

	case "newlength":
		r = append(r, util.LengthIndex(macroName, util.IndexDefinition))
	}

	doc.Writeln(strings.Join(r, "\n"))

	return util.StopTask
}
