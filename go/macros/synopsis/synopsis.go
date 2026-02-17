package synopsis

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/macros/syntax"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"strings"
)

const (
	inSynopsisKey = "synopsis"
	hasOptionsKey = "synopsis has options"
	MacroNameKey  = "MacroNameKey"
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
			"blank item", "blank",
			"example",
			"description",
			"format", "function",
			"heading",
			"name",
			"note",
			"on entry", "on exit",
			"remarks",
			"see also", "see",
			"short", "syntax",
			"src",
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
			"optional",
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

type Synopsis struct {
	name     string // name field
	lineNo   int
	commands []synopsisCommand // list of commands
	trailers []*Synopsis
	prefix   task.Task
}

type synopsisCommand struct {
	lineNo int    // line number
	line   string // trimmed line definition
}

func NewSynopsis(name string, state *state.State) *Synopsis {
	return &Synopsis{
		name:   name,
		lineNo: state.LineNo,
	}
}

func (s *Synopsis) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "synopsis", s)
}

func GetSynopsis(ctx context.Context) *Synopsis {
	if s, ok := ctx.Value("synopsis").(*Synopsis); ok {
		return s
	}
	return nil
}

func (s *Synopsis) Prefix(t task.Task) *Synopsis {
	s.prefix = s.prefix.Then(t)
	return s
}

func (s *Synopsis) Append(b *Synopsis) *Synopsis {
	s.trailers = append(s.trailers, b)
	return s
}

func (s *Synopsis) Add(name, text string) *Synopsis {
	switch name {
	case "", "blank":
		name = "blank item"

	case "option":
		name = "item"

	case "see":
		name = "see also"
	}

	s.commands = append(s.commands, synopsisCommand{
		lineNo: s.lineNo,
		line:   strings.TrimSpace(util.Join(" ", "%%", name, text)),
	})
	return s
}

const (
	synopsysKey = "synopsis.key"
)

func (c *synopsisCommand) run(ctx context.Context) error {
	// Set the state with the stored line
	state := state.GetState(ctx)
	state.LineNo, state.RawLine, state.TrimmedLine = c.lineNo, c.line, c.line
	task.SetMatchContext(c.line, ctx)

	if match := synopsisEntry.FindStringSubmatch(c.line); match != nil {
		return macroSynopsisEntry(ctx, match)
	}

	if match := synopsisEntry2.FindStringSubmatch(c.line); match != nil {
		return macroSynopsisEntry2(ctx, match)
	}

	// Should never be reached
	return state.Errorf("Invalid content processing synopsis\n%s", c.line)
}

func (s *Synopsis) add(state *state.State) {
	s.commands = append(s.commands, synopsisCommand{
		lineNo: state.LineNo,
		line:   state.TrimmedLine,
	})
	s.lineNo = max(s.lineNo, state.LineNo)
}

func (s *Synopsis) Run(ctx context.Context) error {
	state := state.GetState(ctx)
	state.SetBool(hasOptionsKey, false)

	// Builder to use, attach to context
	b := builder.TeXEscape(syntax.HighlightEscaper(ctx))

	if err := s.RunWithBuilder(b, ctx); err != nil {
		return err
	}

	document.GetDocument(ctx).
		Write(b)

	return state.Consume(ctx)
}

func (s *Synopsis) RunWithBuilder(b builder.Builder, ctx context.Context) error {
	ctx = b.WithKey(ctx)

	return state.GetState(ctx).
		RunWithinSection(ctx, s.run)
}

func (s *Synopsis) run(ctx context.Context) error {
	// Attach this instance to the context
	ctx = s.WithKey(ctx)

	b := builder.GetBuilder(ctx)

	// Run any prefix
	if err := s.prefix.Do(ctx); err != nil {
		return err
	}

	b.PgfKeys().PgfKeyBlock(`/retep/synopsis`).
		NL()

	// If defmacro set the src then use it
	if s.name != "" {
		b.PgfKeySet("name").Brace().Append(s.name).End().PgfKeyEnd()
	}

	for _, cmd := range s.commands {
		if err := cmd.run(ctx); err != nil {
			return err
		}
	}

	// End key block and keys
	b.
		End(). // end PgfKeyBlock
		End(). // end PgfKeys
		NL()

	// Run any trailers
	for _, trailer := range s.trailers {
		if err := trailer.RunWithBuilder(b, ctx); err != nil {
			return err
		}
	}

	return nil
}

func MacroSynopsis(ctx context.Context) error {
	state := state.GetState(ctx)
	line := state.TrimmedLine

	if state.IsBool(inSynopsisKey) {

		synopsis := state.GetData(synopsysKey).(*Synopsis)

		switch {
		case synopsisEntry.MatchString(line),
			synopsisEntry2.MatchString(line):
			synopsis.add(state)
			return state.Consume(synopsis.WithKey(ctx))

		case endSynopsisDef.MatchString(line):
			state.Remove(synopsysKey)
			state.SetBool(inSynopsisKey, false)
			return state.RunWithinSection(ctx, synopsis.Run)

		default:
			// This catches anything else within the synopsys block as an error
			return state.Errorf("Invalid content within synopsis\n%s", state.TrimmedLine)
		}

	}

	if startSynopsisDef.MatchString(line) {
		state.SetBool(inSynopsisKey, true)
		state.SetData(synopsysKey, NewSynopsis(state.Get(MacroNameKey), state))
		state.Set(MacroNameKey, "")

		return state.Consume(ctx)
	}

	return nil
}

func macroSynopsisEntry(ctx context.Context, match []string) error {
	state := state.GetState(ctx)

	name, text := match[pSynopsisEntryName], match[pSynopsisEntryText]

	// Translate src to the synopsis key src
	switch name {
	// Convert these to their tt version
	case "syntax", "example":
		name = name + " tt"

	// blank -> blank item
	case "blank":
		name = "blank item"

	// see -> see also
	case "see":
		name = "see also"
	}

	b := builder.GetBuilder(ctx).
		PgfKeySet(name).
		Brace()

	// Additional processing of text per line
	switch name {

	case "syntax tt":
		syntax.EncodeSyntax(text, b)

	// If we have a macro referenced in here then index it
	case "see also":
		for _, e := range strings.Split(text, " ") {
			if util.HasPrefix(e, `\`) {
				b.MacroIndex(e, "").
					Append(e).
					VRef("src:macro:def:" + e)
			}

			b.Append(e).Append(` `)
		}

	default:
		b.Append(text)
	}

	b.End().
		PgfKeyEnd()

	return state.Consume(ctx)
}

func macroSynopsisEntry2(ctx context.Context, match []string) error {
	state := state.GetState(ctx)

	name, label, text := match[pSynopsisEntry2Name], match[pSynopsisEntry2Label], match[pSynopsisEntry2Text]

	b := builder.GetBuilder(ctx)

	switch name {
	case "option", "optional":
		// If first option then add the options header
		if !state.IsBool(hasOptionsKey) {
			state.SetBool(hasOptionsKey, true)

			b.PgfKeySet(`heading`).
				Brace().Append(`Options`).End().
				PgfKeyEnd()
		}

		b.PgfKeySet(`item`).
			Brace().
			NormalFont().
			Color(`programOption`)

		if name == "optional" {
			b.ItShape()
		}

		b.Append(label).
			End()

	default:
		b.PgfKeySet(`item`).
			Brace().Append(label).End()
	}

	b.Brace().
		Append(text).
		End().
		PgfKeyEnd()

	return state.Consume(ctx)
}
