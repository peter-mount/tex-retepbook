package macros

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/index"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
)

var (
	pSyntaxMacro       int
	pSyntaxOption      int
	pSyntaxOptionalOpt int
	syntaxMacro        = regex.New().
		//
		Group(nil).
		// Macro src
		Group(&pSyntaxMacro).Append(`\\[a-zA-Z@]+`).End().
		// {option}
		Or().
		Group(nil).Append(`\{`).
		Group(&pSyntaxOption).Append(`[^}]+`).End().
		Append(`\}`).End().
		// [option]
		Or().
		Group(nil).Append(`\[`).
		Group(&pSyntaxOptionalOpt).Append(`[^]]+`).End().
		Append(`\]`).End().
		//
		End().
		MustCompile()

	pMacroRegex int
	macroRegexS = regex.New().
		//
		Append(`\\textbackslash[ \t]+`).
		Group(&pMacroRegex).Append(`[a-zA-Z@]+`).End()
	macroRegex = macroRegexS.
			MustCompile()
)

func init() {
	fmt.Println(macroRegexS.String())
}

func highlightMacros(src string, ctx context.Context, b builder.Builder) builder.Builder {
	src = util.TexEscape(src)

	matches := macroRegex.FindAllStringSubmatch(src, -1)
	if matches == nil {
		return b.Append(src)
	}

	idx := index.GetIndex(ctx)

	p := 0
	for matchId, match := range macroRegex.FindAllStringIndex(src, -1) {
		if p < match[0] {
			b.Append(src[p:match[0]])
		}
		p = match[1] + 1

		macroName := matches[matchId][pMacroRegex]

		if idx.IsMacroDefined(macroName) {
			b.
				Brace().
				BFSeries().
				Color(`programCommand`).
				Macro(util.TextBackSlash).Append(` `). // Normal not hard spaces
				Append(macroName).
				End()
		} else {
			b.
				Macro(util.TextBackSlash).Append(` `). // Normal not hard spaces
				Append(macroName)
		}
	}

	if p < len(src) {
		b.Append(src[p:])
	}

	return b
}

func encodeSyntax(s string, b builder.Builder) builder.Builder {
	for _, match := range syntaxMacro.FindAllStringSubmatch(s, -1) {
		name, option, optionalOpt := match[pSyntaxMacro], match[pSyntaxOption], match[pSyntaxOptionalOpt]
		switch {
		case name != "":
			b.
				Brace().
				BFSeries().
				Color(`programCommand`).
				Append(name).
				End()

		case option != "":
			b.
				Macro(`\{`).
				Brace().
				Color(`programOption`).
				Append(option).
				End().
				Macro(`\}`)

		case optionalOpt != "":
			b.
				Macro(`[`).
				Brace().
				ItShape().
				Color(`programOption`).
				Append(optionalOpt).
				End().
				Macro(`]`)

		default:
		}
	}

	return b
}
