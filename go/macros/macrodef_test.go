package macros

import (
	"context"
	"github.com/peter-mount/retep/go/distribution"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/index"
	state2 "github.com/peter-mount/retep/go/state"
	task2 "github.com/peter-mount/retep/go/util/task"
	"strings"
	"testing"
)

func Test_macroDefinition(t *testing.T) {
	tests := []struct {
		src          string
		macroDefined string
		comment      string
	}{
		// \def
		{macroDefined: `\simpledef`, src: `\def\simpledef{}`},
		{macroDefined: `\listlength`, src: `\def\listlength#1#2{`},
		// \newcount
		{macroDefined: `\simpleCount`, src: `\newcount\simpleCount`},
		{macroDefined: `\simple@Count`, src: `\newcount\simple@Count`},
		// \newcounter
		{macroDefined: `\simpleCounter`, src: `\newcounter\simpleCounter`},
		{macroDefined: `\simple@Counter`, src: `\newcounter\simple@Counter`},
		// realworld count
		{
			macroDefined: `\@retep@length`,
			src:          `\newcount\@retep@length% Counter used for calculating a list length`,
			comment:      `Counter used for calculating a list length`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.macroDefined, func(t *testing.T) {
			state := state2.NewState("test")
			state.RawLine = tt.src
			state.TrimmedLine = strings.TrimSpace(state.RawLine)
			state.SetBool(macroDisabledFlag, false)

			ctx := state.WithKey(context.Background())

			if err := task2.Of().
				// Run the function
				Then(macroDefinition).
				// Test the results
				Then(func(ctx context.Context) error {
					idx := index.GetIndex(ctx)

					// test matching result
					if match, ok := state.GetData("match").([]string); ok {
						if tt.comment != "" && tt.comment != match[macroDefComment] {
							t.Errorf("Comment expected %q\ngot %q\n", tt.comment, match[macroDefComment])
						}
					} else if match == nil {
						t.Fatalf("Expected match, got none")
					}

					// Macro should be defined
					if !idx.IsMacroDefined(tt.macroDefined) {
						t.Errorf("Expected %q to be defined", tt.macroDefined)
					}

					// macroNameKey should also be set for synopsis
					if got := state.Get(macroNameKey); got != tt.macroDefined {
						t.Errorf("Expected macroNameKey set, got %q", got)
					}

					return nil
				}).
				//
				Using(document.NewDocument).
				Using(distribution.Compile).
				Using(index.NewIndex("testoutput.tex", "/tmp")).
				// Now run it
				Do(ctx); err != nil {
				t.Errorf("task returned %v", err)
			}
		})
	}
}
