package logfile

import (
	"testing"
)

func TestLogFile_undefCtrlSeqRegex(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{
			name: `programRequired`,
			line: `<argument> \programRequired`,
			want: `\programRequired`,
		},
		{
			name: `programStatement`,
			line: `<argument> \programStatement `,
			want: `\programStatement`,
		},
		{
			name: `programSynopsis`,
			line: `l.20 \programSynopsis`,
			want: `\programSynopsis`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match := undefCtrlSeqRegex.FindStringSubmatch(tt.line)

			if match == nil {
				t.Fatal("No match found")
			}

			if match[pUndefCtrlSeqMacro] != tt.want {
				t.Errorf("Macro got %s expected %s\n", match[pUndefCtrlSeqMacro], tt.want)
			}
		})
	}
}
