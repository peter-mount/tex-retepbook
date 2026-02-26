package document

import (
	"fmt"
	"testing"
)

func Test_stripComment(t *testing.T) {
	tests := []struct {
		name          string
		line          string
		wantedContent string
		wantedLabel   string
		wantedEmbed   string
	}{
		{
			name:          "alignment",
			line:          `\raggedright%%LABEL alignment`,
			wantedContent: `\raggedright`,
			wantedLabel:   `alignment`,
		},
		{
			name:          `indent`,
			line:          `\setlength{\RaggedRightParindent}{0em}%%LABEL indent`,
			wantedContent: `\setlength{\RaggedRightParindent}{0em}`,
			wantedLabel:   `indent`,
		},
		{
			name:          `empty comment`,
			line:          `\setlength{\parindent}{0em}%`,
			wantedContent: `\setlength{\parindent}{0em}`,
		},
		{
			name:          "Embed",
			line:          `\setlength{\parskip}{0.5pc}% (**\relax*)`,
			wantedContent: `\setlength{\parskip}{0.5pc}`,
			wantedEmbed:   `(**\relax*)`,
		},
		{
			name:          "spacing",
			line:          `\frenchspacing%%LABEL spacing`,
			wantedContent: `\frenchspacing`,
			wantedLabel:   `spacing`,
		},
		{
			name:          "font",
			line:          `\normalfont%%LABEL font`,
			wantedContent: `\normalfont`,
			wantedLabel:   `font`,
		},
		{
			name:          "size",
			line:          `\footnotesize%%LABEL size`,
			wantedContent: `\footnotesize`,
			wantedLabel:   `size`,
		},
		{
			name:          "with comment",
			line:          `\newlength{\kaomarginskipabove}% Specify the space above a marginfigure, margintable or marginlisting`,
			wantedContent: `\newlength{\kaomarginskipabove}`,
		},
		{
			name:          "no comment",
			line:          `\setlength{\kaomarginskipabove}{3mm plus 2pt minus 2pt}`,
			wantedContent: `\setlength{\kaomarginskipabove}{3mm plus 2pt minus 2pt}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			content, label, embed := stripComment(tt.line)

			if content != tt.wantedContent {
				t.Errorf("stripComment() content got %q, want %q", content, tt.wantedContent)
			}

			if label != tt.wantedLabel {
				t.Errorf("stripComment() label got %q, want %q", label, tt.wantedLabel)
			}

			if embed != tt.wantedEmbed {
				t.Errorf("stripComment() embed got %q, want %q", embed, tt.wantedEmbed)
			}

			if t.Failed() {
				fmt.Println(tt.line)
			}
		})
	}
	fmt.Println(stripCommentRegex)
	fmt.Println(stripCommentRegex2)
}
