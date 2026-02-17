package synopsis

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/index"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/syntax"
	"github.com/peter-mount/retep/go/util/builder"
	task2 "github.com/peter-mount/retep/go/util/task"
	"testing"
)

func TestSynopsis_optionMatcher(t *testing.T) {
	tests := []struct {
		name    string
		lines   []string
		options []string
		want    string
	}{
		{
			name: `No options set`,
			lines: []string{
				`%% syntax \iftest true \fi`,
			},
			want: `\pgfkeys{/retep/synopsis={
name={example},
syntax tt={{\bfseries\color{programCommand}\textbackslash iftest} true {\bfseries\color{programCommand}\textbackslash fi}},
}}
`,
		},
		{
			name: `Single {option} set`,
			lines: []string{
				`%% syntax \iftest{true} \fi`,
				`%% option {true} when true`,
			},
			options: []string{"true"},
			want: `\pgfkeys{/retep/synopsis={
name={example},
syntax tt={{\bfseries\color{programCommand}\textbackslash iftest}\{{\color{programOption}true}\} {\bfseries\color{programCommand}\textbackslash fi}},
heading={Options},
item={\color{programOption}true}{when {\color{programOption}true}},
}}
`,
		},
		{
			name: `Single option set`,
			lines: []string{
				`%% syntax \iftest true \fi`,
				`%% option {true} when true`,
			},
			options: []string{"true"},
			want: `\pgfkeys{/retep/synopsis={
name={example},
syntax tt={{\bfseries\color{programCommand}\textbackslash iftest} {\color{programOption}true} {\bfseries\color{programCommand}\textbackslash fi}},
heading={Options},
item={\color{programOption}true}{when {\color{programOption}true}},
}}
`,
		},
		{
			name: `Two options set`,
			lines: []string{
				`%% syntax \iftest true~code \else false~code \fi`,
				`%% option {true~code} executed when true`,
				`%% option {false~code} executed when false`,
			},
			options: []string{"true~code", "false~code"},
			want: `\pgfkeys{/retep/synopsis={
name={example},
syntax tt={{\bfseries\color{programCommand}\textbackslash iftest} {\color{programOption}true~code} {\bfseries\color{programCommand}\textbackslash else} {\color{programOption}false~code} {\bfseries\color{programCommand}\textbackslash fi}},
heading={Options},
item={\color{programOption}true~code}{executed when true},
item={\color{programOption}false~code}{executed when false},
}}
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := state2.NewState("dummy")
			state.SetBool(inSynopsisKey, true)
			ctx := state.WithKey(context.Background())

			if err := task2.Of().
				Then(MacroSynopsis).
				Using(func(a task2.Task) task2.Task {
					return func(ctx context.Context) error {
						s := NewSynopsis("example", state)
						state.SetData(synopsisKey, s)

						for lineNo, line := range tt.lines {
							state.LineNo = lineNo
							state.SetLine(line)
							if err := a.Do(ctx); err != nil {
								return err
							}
						}

						return nil
					}
				}).
				Then(func(ctx context.Context) error {
					s := state.GetData(synopsisKey).(*Synopsis)

					// Test the required options got set
					for _, opt := range tt.options {
						if !s.HasOption(opt) {
							t.Errorf("Expected option %q defined but it wasn't", opt)
						}
					}

					// Attach the optionMatcher we are testing to the context
					ctx = syntax.WithOptionMapper(ctx, s.optionMatcher)

					// Builder with the HighlightEscaper
					b := builder.TeXEscape(syntax.HighlightEscaper(ctx))

					if err := s.RunWithBuilder(b, ctx); err != nil {
						t.Errorf("Failed to run synopsis: %v", err)
					}

					if got := b.Build(); got != tt.want {
						t.Errorf("optionMatcher() = %v, want %v", got, tt.want)
						fmt.Println(got)
					}

					return nil
				}).
				Using(index.NewIndex("testoutput.tex", "/tmp")).
				// Now run it
				Do(ctx); err != nil {
				t.Errorf("task returned %v", err)
			}

		})
	}
}
