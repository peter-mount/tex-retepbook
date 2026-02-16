package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"strings"
)

const (
	startSynopsis = "%%SYNOPSIS"
	endSynopsis   = "%%ENDSYNOPSIS"
	inSynopsisKey = "synopsis"
)

var (
	startSynopsisDef = regex.New().
				StartOfLine().
				Append(`%%SYNOPSIS`).
				WhiteSpace().EndOfLine().
				MustCompile()

	endSynopsisDef = regex.New().
			StartOfLine().
			Append(`%%END`).
			WhiteSpace().EndOfLine().
			MustCompile()

	pSynopsisEntryName int
	pSynopsisEntryText int
	synopsisEntry      = regex.New().
		//
		StartOfLine().Append(`%%`).
		//
		WhiteSpace().
		OneOf(&pSynopsisEntryName,
			"blank",
			"example",
			"description",
			"format", "function",
			"heading",
			"name",
			"note",
			"onentry", "entry", "onexit", "exit",
			"remarks",
			"see", "seealso",
			"short", "syntax",
		).
		//
		WhiteSpace().
		Group(&pSynopsisEntryText).Append(`.+`).End().
		//
		WhiteSpace().EndOfLine().
		MustCompile()

	pSynopsisEntry2Name  int
	pSynopsisEntry2Label int
	pSynopsisEntry2Text  int
	synopsisEntry2       = regex.New().
		//
		StartOfLine().Append(`%%`).
		//
		WhiteSpace().
		OneOf(&pSynopsisEntry2Name,
			"item",
			"option",
		).
		// option label within {}
		WhiteSpace().
		Group(nil).
		Append(`\{`).
		Group(&pSynopsisEntry2Label).Append(`[^\}]+`).End().
		Append(`\}`).
		End().
		//
		WhiteSpace().
		Group(&pSynopsisEntry2Text).Append(`.+`).End().
		WhiteSpace().EndOfLine().
		MustCompile()
)

func macroSynopsis(ctx context.Context) error {
	doc := document.GetDocument(ctx)

	state := state.GetState(ctx)
	line := state.TrimmedLine

	if state.IsBool(inSynopsisKey) {

		if match := synopsisEntry.FindStringSubmatch(line); match != nil {
			return macroSynopsisEntry(ctx, match)
		}

		if match := synopsisEntry2.FindStringSubmatch(line); match != nil {
			return macroSynopsisEntry2(ctx, match)
		}

		if endSynopsisDef.MatchString(line) {
			state.SetBool(inSynopsisKey, false)

			doc.Write(builder.TeX().
				Macro(`}}`).
				NL())

			return state.Consume()
		}

		// This catches anything else within the synopsys block as an error
		return state.Errorf("Invalid content within synopsis\n%s", state.TrimmedLine)
	} else if startSynopsisDef.MatchString(line) {
		state.SetBool(inSynopsisKey, true)

		doc.Write(builder.TeX().
			Macro(`\pgfkeys{/retep/synopsis={`).
			NL())

		return state.Consume()
	}

	return nil
}

func macroSynopsisEntry(ctx context.Context, match []string) error {
	state := state.GetState(ctx)

	name, text := match[pSynopsisEntryName], match[pSynopsisEntryText]

	switch name {
	// Convert these to their tt version
	case "syntax", "example":
		name = name + " tt"

	// blank -> blank item
	case "blank":
		name = "blank item"

	// These are "on entry" and "on exit"
	case "onentry", "onexit", "entry", "exit":
		name = "on " + strings.TrimPrefix(name, "on")

	case "see", "seealso":
		name = "see also"
	}

	document.GetDocument(ctx).
		Write(builder.TeX().
			Append(name).Append(`=`).
			Brace().Append(text).End().
			Append(`,`).
			NL())

	return state.Consume()
}

func macroSynopsisEntry2(ctx context.Context, match []string) error {
	state := state.GetState(ctx)

	_, label, text := match[pSynopsisEntry2Name], match[pSynopsisEntry2Label], match[pSynopsisEntry2Text]

	document.GetDocument(ctx).
		Write(builder.TeX().
			Append(`item=`).
			Brace().Append(label).End().
			Brace().Append(text).End().
			Append(`,`).
			NL())

	return state.Consume()
}
