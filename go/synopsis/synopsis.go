package synopsis

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/syntax"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/task"
	"strings"
)

type Synopsis struct {
	name              string            // name field
	lineNo            int               // line number in source file
	commands          []synopsisCommand // list of commands
	prefix            task.Task         // task run at the start of a synopsis
	trailers          []*Synopsis       // If defined these get appended, see \newif on how it generates its own synopses
	options           map[string]bool   // Options, true if optional
	optionHeaderShown bool              // True if the OptionsHeading header has been shown
	state             *state.State      // State
	lastKey           string            // The last key used
}

func NewSynopsis(name string, state *state.State) *Synopsis {
	return &Synopsis{
		name:    name,
		lineNo:  state.LineNo,
		options: make(map[string]bool),
		state:   state,
	}
}

func (s *Synopsis) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, synopsisKey, s)
}

func GetSynopsis(ctx context.Context) *Synopsis {
	if s, ok := ctx.Value(synopsisKey).(*Synopsis); ok {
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

	cmd := synopsisCommand{
		lineNo: s.lineNo,
		line:   strings.TrimSpace(util.Join(" ", "%%", name, text)),
	}
	s.commands = append(s.commands, cmd)

	s.parseOption(cmd.line)

	return s
}

func (s *Synopsis) add() {
	s.commands = append(s.commands, synopsisCommand{
		lineNo: s.state.LineNo,
		line:   s.state.TrimmedLine,
	})
	s.lineNo = max(s.lineNo, s.state.LineNo)
}

func (s *Synopsis) Run(ctx context.Context) error {
	state := state.GetState(ctx)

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

	// Use our option manager
	ctx = syntax.WithOptionMapper(ctx, s.optionMatcher)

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
