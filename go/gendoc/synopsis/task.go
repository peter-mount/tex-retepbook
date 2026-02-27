package synopsis

import (
	"context"
	"github.com/peter-mount/retep/go/gendoc/document"
	"github.com/peter-mount/retep/go/gendoc/syntax"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"strings"
)

// MacroSynopsis task to look for synopsis definitions
func MacroSynopsis(ctx context.Context) error {
	state := state2.GetState(ctx)
	line := state.TrimmedLine

	// We are inside a SYNOPSIS...END block
	if state.IsBool(inSynopsisKey) {

		synopsis := state.GetData(synopsisKey).(*Synopsis)

		switch {
		// If we have a valid synopsis row then append it to the Synopsis struct
		case synopsisEntry.MatchString(line):
			synopsis.add()
			return state.Consume(ctx)

		// For rows with a label, we need to extract it to check for options
		case synopsisEntry2.MatchString(line):
			synopsis.parseOption(line)
			synopsis.add()
			return state.Consume(ctx)

		// %%END marker so write the Synopsis to the document
		case endSynopsisDef.MatchString(line):
			state.Remove(synopsisKey)
			state.SetBool(inSynopsisKey, false)
			return state.RunWithinSection(ctx, synopsis.Run)

		// This catches anything else within the synopsys block as an error
		default:
			return state.Errorf("Invalid content within synopsis\n%s", state.TrimmedLine)
		}

	}

	// Look for the %%SYNOPSIS start marker and start one when found
	if startSynopsisDef.MatchString(line) {
		state.SetBool(inSynopsisKey, true)
		state.SetData(synopsisKey, NewSynopsis(state.Get(MacroNameKey), state))
		state.Set(MacroNameKey, "")

		return state.Consume(ctx)
	}

	return nil
}

// macroSynopsisEntry handles a normal synopsis line which has just the text
func (s *Synopsis) macroSynopsisEntry(ctx context.Context, match []string) error {
	//state := state2.GetState(ctx)

	name, text := match[pSynopsisEntryName], match[pSynopsisEntryText]

	b := builder.GetBuilder(ctx)

	{
		item := name
		if item == s.lastKey {
			item = BlankItem
		}
		b.PgfKeySet(convertType(item)).
			Brace()
	}

	s.lastKey = name

	// Additional processing of text per line
	switch name {

	// Function is treated as raw TeX
	case Function:
		b.Macro(text)

	// Highlight where options appear
	case Syntax, SyntaxTT:
		syntax.EncodeSyntax(text, b, ctx)

	// If we have a macro referenced in here then index it and break the line so each one appears on its own.
	// We also add a reference so if it's not on the same page then we include "on page 1234"
	case See, SeeAlso:
		for _, e := range strings.Split(text, " ") {
			if util.HasPrefix(e, `\`) && document.GetContent(ctx).IsMacroDefined(e) {
				label := util.LabelKey(macroPrefix, e)
				b.
					MacroIndex(e, "").
					Append(e).
					Macro(`\vpagerefcompare`).
					Brace().Macro(label).End().
					Brace().Macro(util.LabelKey(macroPrefix, s.name)).End().
					Brace().End().
					Brace().
					Space().
					Macro(`\vpageref`).Brace().Macro(label).End().
					End().
					Append(`\\`) // Do not use NewLine() as that appends a \n which can break the key value
			} else if vrefMatch := synopsisRef.FindStringSubmatch(e); vrefMatch != nil {
				label := util.LabelKey("", vrefMatch[pSynopsisRefLabel])
				b.
					Append(vrefMatch[pSynopsisRefPrefix]).
					Space().
					Macro(vrefMatch[pSynopsisRefType]).
					Brace().Macro(label).End().
					Append(`\\`) // Do not use NewLine() as that appends a \n which can break the key value
			} else {
				b.
					Append(e).
					SoftSpace()
			}
		}

	default:
		b.Append(text)
	}

	b.End().
		PgfKeyEnd()

	return nil //state.Consume(ctx)
}

// macroSynopsisEntry2 handles synopsis lines which take a {label} parameter before the text
func (s *Synopsis) macroSynopsisEntry2(ctx context.Context, match []string) error {
	state := state2.GetState(ctx)

	name, label, text := match[pSynopsisEntry2Name], match[pSynopsisEntry2Label], match[pSynopsisEntry2Text]

	b := builder.GetBuilder(ctx)

	switch name {
	case Option, Optional:
		// If first option then add the options header
		if !s.optionHeaderShown {
			s.optionHeaderShown = true
			b.PgfKeySet(Heading).
				Brace().Append(OptionsHeading).End().
				PgfKeyEnd()
		}

		b.PgfKeySet(Item).
			Brace()
		s.formatOption(label, b)
		b.End()

	default:
		b.PgfKeySet(Item).
			Brace().Append(label).End()
	}

	b.Brace().
		Append(text).
		End().
		PgfKeyEnd()

	return state.Consume(ctx)
}
