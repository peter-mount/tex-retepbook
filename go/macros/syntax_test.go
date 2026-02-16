package macros

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/index"
	"github.com/peter-mount/retep/go/util/builder"
	task2 "github.com/peter-mount/retep/go/util/task"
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
					idx := index.GetIndex(ctx)
					idx.DefineMacro("mymacro")
					idx.DefineMacro("endmymacro")
					return nil
				}).
				// Test our test macros are present
				Then(func(ctx context.Context) error {
					idx := index.GetIndex(ctx)
					if !idx.IsMacroDefined("mymacro") {
						t.Errorf("mymacro undefined")
					}
					return nil
				}).
				// Test the function
				Then(func(ctx context.Context) error {
					b := highlightMacros(tt.src, ctx, builder.TeX())
					got := b.Build()
					if got != tt.want {
						fmt.Printf("Result:\nGot  %q\nWant %q\n", got, tt.want)
						t.Errorf("highlightMacros() = %v, want %v", got, tt.want)
					}
					return nil
				}).
				//
				Using(index.NewIndex("testoutput.tex", "/tmp")).
				Do(context.Background()); err != nil {
				t.Errorf("task returned %v", err)
			}
		})
	}
}
