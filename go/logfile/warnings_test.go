package logfile

import (
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"testing"
)

func TestWarningRegex(t *testing.T) {
	tests := []struct {
		name        string
		line        string
		wantLine    string
		wantPage    string
		wantMessage string
		wantType    string
		wantRef     string
		wantDef     string
	}{
		{
			name:        "citation",
			line:        `LaTeX Warning: Citation 'kaobook' on page 7 undefined on input line 3.`,
			wantMessage: "Citation 'kaobook' undefined",
			wantLine:    "3",
			wantPage:    "7",
			wantType:    "Citation",
			wantRef:     "kaobook",
		},
		{
			name:        "hyperreference",
			line:        "LaTeX Warning: Hyper reference `retep:paper:styles:notes:titled' on page 72 undefined on input line 6.",
			wantMessage: "Hyper reference `retep:paper:styles:notes:titled' undefined",
			wantLine:    "6",
			wantPage:    "72",
			wantType:    "Hyper reference",
			wantRef:     "retep:paper:styles:notes:titled",
		},
		{
			name:        "reference",
			line:        "LaTeX Warning: Reference `retep:paper:styles' on page 63 undefined on input line 24.",
			wantMessage: "Reference `retep:paper:styles' undefined",
			wantLine:    "24",
			wantPage:    "63",
			wantType:    "Reference",
			wantRef:     "retep:paper:styles",
			wantDef:     "undefined",
		},
		{
			name:        "marginpar",
			line:        "LaTeX Warning: Marginpar on page 74 moved.",
			wantMessage: "Marginpar moved",
			wantPage:    "74",
			wantType:    "Marginpar",
			wantDef:     "moved",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match := warningRegex.FindStringSubmatch(tt.line)
			if match == nil {
				t.Errorf("No match found")
				return
			}

			if tt.wantLine != "" && tt.wantLine != match[pWarningLine] {
				t.Errorf("Wrong line = %q, wanted %q", match[pWarningLine], tt.wantLine)
			}

			if tt.wantPage != "" && tt.wantPage != match[pWarningPage] {
				t.Errorf("Wrong page = %q, wanted %q", match[pWarningPage], tt.wantPage)
			}

			// Message is formed of multiple fields, which have page removed
			msg := util.JoinNonBlank(" ", match[pWarningMessage], match[pWarningDef])
			if tt.wantMessage != "" && tt.wantMessage != msg {
				t.Errorf("Wrong message = %q, wanted %q", msg, tt.wantMessage)
			}

			// We have 2 fields
			if tt.wantType != "" {
				matchType := match[pWarningType]
				switch {
				case match[pWarningType2] != "" && matchType != "":
					t.Errorf("Both match types set? %q %q", matchType, match[pWarningType2])

				case match[pWarningType2] != "":
					matchType = match[pWarningType2]
				}

				if tt.wantType != matchType {
					t.Errorf("Wrong type = %q, wanted %q", matchType, tt.wantType)
				}
			}

			if tt.wantRef != "" && tt.wantRef != match[pWarningRef] {
				t.Errorf("Wrong ref = %q, wanted %q", match[pWarningRef], tt.wantRef)
			}

			if tt.wantDef != "" && tt.wantDef != match[pWarningDef] {
				t.Errorf("Wrong def = %q, wanted %q", match[pWarningDef], tt.wantDef)
			}

			if t.Failed() {
				fmt.Printf(
					"text %q\ntype %q %q\n ref %q\n def %q\nline %q\npage %q\n",
					match[pWarningMessage],
					match[pWarningType], match[pWarningType2],
					match[pWarningRef],
					match[pWarningDef],
					match[pWarningLine],
					match[pWarningPage],
				)
			}

		})
	}
}
