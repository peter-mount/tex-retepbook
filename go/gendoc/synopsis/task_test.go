package synopsis

import (
	"strings"
	"testing"
)

func TestSynopsis_synopsisRef(t *testing.T) {
	tests := []struct {
		name       string
		line       string
		wantType   string
		wantPrefix string
		wantLabel  string
	}{
		{
			name:      `vpageref`,
			line:      `\vpageref{key:retep:book:back:recursion}`,
			wantType:  `\vpageref`,
			wantLabel: `key:retep:book:back:recursion`,
		},
		{
			name:       `vpageref prefix`,
			line:       `prefix\vpageref{key:retep:book:back:recursion}`,
			wantPrefix: `prefix`,
			wantType:   `\vpageref`,
			wantLabel:  `key:retep:book:back:recursion`,
		},
		{
			name:       `vpageref prefix nbsp`,
			line:       `prefix~\vpageref{key:retep:book:back:recursion}`,
			wantPrefix: `prefix~`,
			wantType:   `\vpageref`,
			wantLabel:  `key:retep:book:back:recursion`,
		},
		{
			name:      `vref`,
			line:      `\vref{key:retep:book:back:recursion}`,
			wantType:  `\vref`,
			wantLabel: `key:retep:book:back:recursion`,
		},
		{
			name:       `vref prefix`,
			line:       `prefix\vref{key:retep:book:back:recursion}`,
			wantPrefix: `prefix`,
			wantType:   `\vref`,
			wantLabel:  `key:retep:book:back:recursion`,
		},
		{
			name:       `vref prefix nbsp`,
			line:       `prefix~\vref{key:retep:book:back:recursion}`,
			wantPrefix: `prefix~`,
			wantType:   `\vref`,
			wantLabel:  `key:retep:book:back:recursion`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, s := range strings.Split(tt.line, " ") {
				got := synopsisRef.FindStringSubmatch(s)

				if got == nil {
					t.Errorf("No match")
				} else {
					prefix, lType, label := got[pSynopsisRefPrefix], got[pSynopsisRefType], got[pSynopsisRefLabel]
					if tt.wantPrefix != prefix {
						t.Errorf("prefix got %q expected %q", prefix, tt.wantPrefix)
					}
					if tt.wantType != lType {
						t.Errorf("type got %q expected %q", lType, tt.wantType)
					}
					if tt.wantLabel != label {
						t.Errorf("ref got %q expected %q", label, tt.wantLabel)
					}
				}
			}
		})
	}
}
