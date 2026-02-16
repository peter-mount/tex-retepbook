package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"strings"
)

const (
	inSynopsisKey = "synopsis"
	hasOptionsKey = "synopsis has options"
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
		state.SetBool(hasOptionsKey, false)

		b := builder.TeX().
			Macro(`\pgfkeys{/retep/synopsis={`).
			NL()

		// If defmacro set the name then use it
		if macroName := state.Get(macroNameKey); macroName != "" {
			b.Append(`name=`).
				Brace().Append(macroName).End().Append(`,`).
				NL()
			state.Set(macroNameKey, "")
		}

		doc.Write(b)

		return state.Consume()
	}

	return nil
}

func macroSynopsisEntry(ctx context.Context, match []string) error {
	state := state.GetState(ctx)

	name, text := match[pSynopsisEntryName], match[pSynopsisEntryText]

	// Translate name to the synopsis key name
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

	b := builder.TeX().
		Append(name).Append(`=`).
		Brace()

	// Additional processing of text per line
	switch name {
	// If we have a macro referenced in here then index it
	case "see also":
		b.Append(text)

		for _, e := range strings.Split(text, " ") {
			if util.HasPrefix(e, `\`) {
				b.MacroIndex(e, "")
			}
		}

	default:
		b.Append(text)
	}

	b.End().
		Append(`,`).
		NL()

	document.GetDocument(ctx).
		Write(b)
	return state.Consume()
}

func macroSynopsisEntry2(ctx context.Context, match []string) error {
	state := state.GetState(ctx)

	name, label, text := match[pSynopsisEntry2Name], match[pSynopsisEntry2Label], match[pSynopsisEntry2Text]

	b := builder.TeX()

	switch name {
	case "option":
		// If first option then add the options header
		if !state.IsBool(hasOptionsKey) {
			state.SetBool(hasOptionsKey, true)
			b.Append(`heading=`).
				Brace().Append(`Options`).End().
				Append(`,`).
				NL()
		}

		b.Append(`item=`).
			Brace().
			NormalFont().
			TextIT().Append(label).End().
			End().
			Brace().Append(text).End().
			Append(`,`).
			NL()

	default:
		b.Append(`item=`).
			Brace().Append(label).End().
			Brace().Append(text).End().
			Append(`,`).
			NL()
	}

	document.GetDocument(ctx).
		Write(b)

	return state.Consume()
}
