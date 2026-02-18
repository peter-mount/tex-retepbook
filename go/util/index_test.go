package util

import (
	"fmt"
	"testing"
)

func TestEscapeIndexTitle(t *testing.T) {
	tests := []struct {
		title      string
		titleStyle string
		sortPrefix string
		want       string
	}{
		{
			title: `\appendix`,
			want:  `appendix@\textbackslash appendix`,
		},
		{
			title: `appendix`,
			want:  `appendix`,
		},
		{
			title: `\appendixfalse`,
			want:  `appendixfalse@\textbackslash appendixfalse`,
		},
		{
			title: `\appendixtrue`,
			want:  `appendixtrue@\textbackslash appendixtrue`,
		},
		{
			title: `\textbackslash appendixfalse`,
			want:  `appendixfalse@\textbackslash appendixfalse`,
		},
		{
			title: `\appendixtrue`,
			want:  `appendixtrue@\textbackslash appendixtrue`,
		},
		// category
		{
			title: `macros!\appendix`,
			want:  `macros!appendix@\textbackslash appendix`,
		},
		{
			title: `macros!appendix`,
			want:  `macros!appendix`,
		},
		{
			title: `\macros!\appendix`,
			want:  `macros@\textbackslash macros!appendix@\textbackslash appendix`,
		},
		{
			title: `\macros!appendix`,
			want:  `macros@\textbackslash macros!appendix`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			if got := EscapeIndexTitle(tt.title, tt.titleStyle, tt.sortPrefix); got != tt.want {
				fmt.Println(got)
				t.Errorf("EscapeIndexTitle() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsMacroPublic(t *testing.T) {
	type args struct {
		macroName string
	}
	tests := []struct {
		name  string
		args  args
		want  bool
		want1 string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := IsMacroPublic(tt.args.macroName)
			if got != tt.want {
				t.Errorf("IsMacroPublic() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("IsMacroPublic() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}
