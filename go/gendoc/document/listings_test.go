package document

import (
	"testing"
)

func Test_stripCommentRegex(t *testing.T) {
	tests := []struct {
		line          string
		wantedNoMatch bool
		wantedLabel   string
		wantedEmbed   string
	}{
		{
			line:        `	\raggedright%%LABEL alignment`,
			wantedLabel: `alignment`,
		},
		{
			line:        `\setlength{\RaggedRightParindent}{0em}%%LABEL indent`,
			wantedLabel: `indent`,
		},
		{
			line:          `\setlength{\parindent}{0em}%`,
			wantedNoMatch: true,
		},
		{
			line:        `\setlength{\parskip}{0.5pc}% (**\relax*)`,
			wantedEmbed: `(**\relax*)`,
		},
		{
			line:        `\frenchspacing%%LABEL spacing`,
			wantedLabel: `spacing`,
		},
		{
			line:        `\normalfont%%LABEL font`,
			wantedLabel: `font`,
		},
		{
			line:        `\footnotesize%%LABEL size`,
			wantedLabel: `size`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.wantedLabel, func(t *testing.T) {

			got := stripCommentRegex.FindStringSubmatch(tt.line)

			switch {
			case got == nil && tt.wantedNoMatch:
				// We passed

			case got == nil:
				t.Fatalf("No match, expected %q", tt.wantedLabel)

			case tt.wantedLabel != "" && got[pStripCommentLabel] != tt.wantedLabel:
				t.Errorf("stripCommentRegex got %q, want %q", got[pStripCommentLabel], tt.wantedLabel)

			case tt.wantedEmbed != "" && got[pStripCommentEmbed] != tt.wantedEmbed:
				t.Errorf("stripCommentRegex got %q, want %q", got[pStripCommentEmbed], tt.wantedEmbed)
			}
		})
	}
}
