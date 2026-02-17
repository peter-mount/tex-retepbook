package macros

import (
	"context"
	"github.com/peter-mount/retep/go/distribution"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/index"
	"github.com/peter-mount/retep/go/macros/synopsis"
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
		// \let
		{
			macroDefined: `\@retep@appdx@oldAppendix`,
			src:          `\let\@retep@appdx@oldAppendix=\appendix% Copy original command`,
			comment:      `Copy original command`,
		},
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
		// newif
		{
			macroDefined: `\ifshowappendixpart`,
			src:          `\newif\ifshowappendixpart \showappendixparttrue% if to determine if the part is required before the appendices`,
			comment:      `if to determine if the part is required before the appendices`,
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
					match, _ := state.GetData("match").([]string)

					switch {
					case match == nil:
						t.Fatalf("Expected match, got none")

					case len(match) < macroDefComment: // works as comment is the last capture group
						t.Errorf("Expected %d matches, got %d", macroDefComment, len(match))

					case tt.comment != match[macroDefComment]:
						t.Errorf("Comment expected %q\ngot %q\n", tt.comment, match[macroDefComment])

					// Macro should be defined
					case !idx.IsMacroDefined(tt.macroDefined):
						t.Errorf("Expected %q to be defined", tt.macroDefined)

					// MacroNameKey should also be set for synopsis
					case state.Get(synopsis.MacroNameKey) != tt.macroDefined:
						t.Errorf("Expected MacroNameKey set, got %q", state.Get(synopsis.MacroNameKey))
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
