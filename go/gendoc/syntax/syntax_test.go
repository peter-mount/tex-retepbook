package syntax

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/gendoc/document"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util/builder"
	task2 "github.com/peter-mount/retep/go/util/task"
	"reflect"
	"strconv"
	"testing"
)

func Test_highlightMacros(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{
			src:  `\mymacro`,
			want: `{\bfseries\color{programCommand}\textbackslash mymacro}`,
		},
		{
			src:  `Then we call \mymacro{\anotther} with more information`,
			want: `Then we call {\bfseries\color{programCommand}\textbackslash mymacro}\{\textbackslash anotther\} with more information`,
		},
		{
			src:  `Then we call \mymacro{with some text}`,
			want: `Then we call {\bfseries\color{programCommand}\textbackslash mymacro}\{with some text\}`,
		},
		{
			src:  `\texttt{\mymacro}`,
			want: `\textbackslash texttt\{{\bfseries\color{programCommand}\textbackslash mymacro}\}`,
		},
		{
			src:  `\mymacro{hello \mymacro{world}}`,
			want: `{\bfseries\color{programCommand}\textbackslash mymacro}\{hello {\bfseries\color{programCommand}\textbackslash mymacro}\{world\}\}`,
		},
		{
			src:  `\mymacro ... \mymacro`,
			want: `{\bfseries\color{programCommand}\textbackslash mymacro} \dots  {\bfseries\color{programCommand}\textbackslash mymacro}`,
		},
		{
			src:  `\begin{mymacro} ... \end{mymacro}`,
			want: `\textbackslash begin\{{\bfseries\color{programStatement}mymacro}\} \dots  \textbackslash end\{{\bfseries\color{programStatement}mymacro}\}`,
		},
		{
			src:  `\begin{itemised} ... \end{itemised}`,
			want: `\textbackslash begin\{itemised\} \dots  \textbackslash end\{itemised\}`,
		},
	}
	for ti, tt := range tests {
		t.Run(strconv.Itoa(ti), func(t *testing.T) {
			if err := task2.Of().
				// Configure the index
				Then(func(ctx context.Context) error {
					idx := document.GetContent(ctx)
					idx.DefineMacro("mymacro")
					idx.DefineMacro("endmymacro")
					return nil
				}).
				// Test our test macros are present
				Then(func(ctx context.Context) error {
					idx := document.GetContent(ctx)
					if !idx.IsMacroDefined("mymacro") {
						t.Errorf("mymacro undefined")
					}
					return nil
				}).
				// Test the function
				Then(func(ctx context.Context) error {
					// Builder with the HighlightEscaper we are testing
					b := builder.TeX()

					if err := b.WithEscape(HighlightEscaper(ctx), func(b builder.Builder) error {
						b.Append(tt.src)
						return nil
					}); err != nil {
						return err
					}

					got := b.Build()

					if got != tt.want {
						fmt.Printf("Result:\nGot  %q\nWant %q\n", got, tt.want)
						t.Errorf("highlightMacros() = %v, want %v", got, tt.want)
					}
					return nil
				}).
				//
				Using(document.NewContent).
				Using(state.NewGlobalState).
				Do(context.Background()); err != nil {
				t.Errorf("task returned %v", err)
			}
		})
	}
}

func TestEncodeSyntax(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		want    string
		declare []string
	}{
		{
			name: "undefined macro",
			line: `\myMacro test \fi`,
			want: `\textbackslash myMacro test \textbackslash fi`,
		},
		{
			name:    "defined macro",
			line:    `\myMacro test \fi`,
			want:    `{\bfseries\color{programCommand}\textbackslash myMacro} test \textbackslash fi`,
			declare: []string{"myMacro"},
		},
		{
			name: "undefined macro 2",
			line: `\myMacro test \else false \fi`,
			want: `\textbackslash myMacro test \textbackslash else false \textbackslash fi`,
		},
		{
			name:    "defined macro 2",
			line:    `\myMacro test \else false \fi`,
			want:    `{\bfseries\color{programCommand}\textbackslash myMacro} test \textbackslash else false \textbackslash fi`,
			declare: []string{"myMacro"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := task2.Of().
				Then(func(ctx context.Context) error {

					for _, m := range tt.declare {
						document.GetContent(ctx).DefineMacro(m)
					}

					b := builder.TeX()
					_ = EncodeSyntax(tt.line, b, ctx)

					if got := b.Build(); !reflect.DeepEqual(got, tt.want) {
						fmt.Println(got)
						t.Errorf("EncodeSyntax() = %v, want %v", got, tt.want)
					}
					return nil
				}).
				Using(document.NewContent).
				Using(state.NewGlobalState).
				Do(context.Background()); err != nil {
				t.Errorf("Failed with %v", err)
			}
		})
	}
}
