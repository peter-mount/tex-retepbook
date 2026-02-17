package syntax

import (
	"context"
	"github.com/peter-mount/retep/go/index"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
)

const (
	macroNameRegex = `[a-zA-Z@]+`
	macroBackslash = `\\textbackslash[ \t]+`
)

var (
	pSyntaxMacro       int
	pSyntaxOption      int
	pSyntaxOptionalOpt int

	syntaxMacro = regex.New().
		//
		Group(nil).
		// Macro src
		Group(&pSyntaxMacro).Append(`\\`).Append(macroNameRegex).End().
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

	pMacroRegex       int
	pSyntaxBeginGroup int

	macroRegex = regex.New().
		//
		Append(macroBackslash).
		Group(&pMacroRegex).Append(macroNameRegex).End().
		//
		OptionalGroup(nil).
		Append(`\\\{`).
		Group(&pSyntaxBeginGroup).Append(macroNameRegex).End().
		Append(`\\\}`).
		End().
		MustCompile()
)

// HighlightEscaper returns a builder.Escaper to highlight content in a builder.Builder
func HighlightEscaper(ctx context.Context) builder.Escaper {
	return func(s string, b builder.Builder) builder.Builder {
		return highlightMacros(s, ctx, b)
	}
}

func highlightMacros(src string, ctx context.Context, b builder.Builder) builder.Builder {
	src = util.TexEscape(src)

	matches := macroRegex.FindAllStringSubmatch(src, -1)
	if matches == nil {
		return b.Macro(src)
	}

	idx := index.GetIndex(ctx)

	p := 0
	for matchId, match := range macroRegex.FindAllStringIndex(src, -1) {
		if p < match[0] {
			b.Macro(src[p:match[0]])
		}
		p = match[1]

		groupMatch := matches[matchId]
		macroName, beginName := groupMatch[pMacroRegex], groupMatch[pSyntaxBeginGroup]

		switch {
		// \begin{macro} or \end{macro}
		// \end requires \endmacro defined
		case macroName == "begin" && beginName != "" && idx.IsMacroDefined(beginName),
			macroName == "end" && beginName != "" && idx.IsMacroDefined(`end`+beginName):
			b.
				Append(`\` + macroName).
				// Append { } so we show that in the output but Brace() to wrap the styling
				Append(`{`).
				Brace().
				BFSeries().
				Color(`programStatement`).
				Macro(beginName).
				End().
				Append(`}`)

		// \macro and it's defined
		case idx.IsMacroDefined(macroName):
			b.
				// Style a known macro
				Brace().
				BFSeries().
				Color(`programCommand`).
				Macro(util.TextBackSlash).Append(` `). // Normal not hard spaces
				Macro(macroName).
				End().
				// If we have captured beginName here then write it back
				If(beginName != "", func(b builder.Builder) builder.Builder {
					return b.Append(`{`).Macro(beginName).Append(`}`)
				})

		default:
			b.
				Macro(util.TextBackSlash).Append(` `). // Normal not hard spaces
				Macro(macroName).
				// If we have captured beginName here then write it back
				If(beginName != "", func(b builder.Builder) builder.Builder {
					return b.Append(`{`).Macro(beginName).Append(`}`)
				})
		}
	}

	if p < len(src) {
		b.Macro(src[p:])
	}

	return b
}

func EncodeSyntax(s string, b builder.Builder) builder.Builder {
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
