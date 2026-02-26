package synopsis

import (
	"context"
	"github.com/peter-mount/retep/go/gendoc/document"
	"github.com/peter-mount/retep/go/gendoc/syntax"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/task"
	"strings"
)

type Synopsis struct {
	name              string          // name field
	lineNo            int             // line number in source file
	commands          []*command      // list of commands
	prefix            task.Task       // task run at the start of a synopsis
	trailers          []*Synopsis     // If defined these get appended, see \newif on how it generates its own synopses
	options           map[string]bool // Options, true if optional
	optionHeaderShown bool            // True if the OptionsHeading header has been shown
	hasName           bool            // True if Name entry inserted
	state             *state.State    // State
	lastKey           string          // The last key used
}

func NewSynopsis(name string, state *state.State) *Synopsis {
	return &Synopsis{
		name:    name,
		lineNo:  state.LineNo,
		options: make(map[string]bool),
		state:   state,
	}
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
	cmd := s.addCommand(
		s.lineNo,
		strings.TrimSpace(util.Join(" ", "%%", name, text)))

	s.parseOption(cmd.line)

	return s
}

func (s *Synopsis) add() {
	s.addCommand(max(s.lineNo, s.state.LineNo), s.state.TrimmedLine)
}

func (s *Synopsis) addCommand(lineNo int, line string) *command {
	switch getLineKey(line) {
	case Name:
		s.hasName = true
	}

	cmd := &command{
		lineNo:   lineNo,
		line:     line,
		synopsis: s,
	}
	s.commands = append(s.commands, cmd)

	return cmd
}

// Run runs teh Synopsis and writes it to the current document
func (s *Synopsis) Run(ctx context.Context) error {
	state := state.GetState(ctx)

	b := builder.TeX()

	if err := s.RunWithBuilder(b, ctx); err != nil {
		return err
	}

	document.GetDocument(ctx).
		Write(ctx, b)

	return state.Consume(ctx)
}

// RunWithBuilder runs the Synopsis writing it to the provided Builder
func (s *Synopsis) RunWithBuilder(b builder.Builder, ctx context.Context) error {
	ctx = b.WithKey(ctx)

	// Use our option manager
	ctx = syntax.WithOptionMapper(ctx, s.optionMatcher)

	return b.WithEscape(
		syntax.HighlightEscaper(ctx),
		func(b builder.Builder) error {
			return state.GetState(ctx).
				RunWithinSection(ctx, s.run)
		})
}

func (s *Synopsis) run(ctx context.Context) error {
	// If defmacro and no name yet then add it before we sort the commands
	if s.name != "" && !s.hasName {
		s.Add(Name, s.name)
	}

	// Sort the commands by their key
	s.sortCommands()

	b := builder.GetBuilder(ctx)

	// Run any prefix
	if err := s.prefix.Do(ctx); err != nil {
		return err
	}

	// Start the synopsis
	s.lastKey = ""
	b.PgfKeys().
		PgfKeyBlock(synopsisPgfKey).
		NL()

	// Run each command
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
