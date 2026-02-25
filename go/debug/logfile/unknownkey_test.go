package logfile

import (
	"strings"
	"testing"
)

func TestLogFile_unknownKeyRegex(t *testing.T) {
	tests := []struct {
		name string
		line []string
		want string
	}{
		{
			name: `synopsis`,
			line: []string{
				`! Package pgfkeys Error: I do not know the key '/retep/synopsis', to which you `,
				`passed 'name={{\bfseries \color {programCommand}\textbackslash marginlayout}}, `,
				`description={Defines the primary layout of all books.},', and I am going to ign`,
				`ore it. Perhaps you misspelled it.`,
			},
			want: `/retep/synopsis`,
		},
		{
			name: `synopsis`,
			line: []string{
				`! Package pgfkeys Error: I do not know the key '/retep/synopsis', to which you`,
				`passed 'name={{\bfseries \color {programCommand}\textbackslash IfWideLayout}}, `,
				`description={Alternative to \textbackslash ifwidelayout true code \textbackslas`,
				`h else false code \textbackslash fi}, syntax tt={{\bfseries \color {programComm`,
				`and}\textbackslash IfWideLayout}\{true code\}\{false code\}}, heading={Options}`,
				`, item={\color {programOption}true code}{code to execute if we are in a wide la`,
				`yout}, item={\color {programOption}false code}{code to execute if we are in mar`,
				`gin layout},', and I am going to ignore it. Perhaps you misspelled it.`,
			},
			want: `/retep/synopsis`,
		},
		{
			name: `syntax error`,
			line: []string{
				`! Package pgfkeys Error: I do not know the key '/retep/synopsis/syntax{\T1\text`,
				`backslash retepCommonTable\{key\}\{before\}\{code\}}' and I am going to ignore`,
				`it. Perhaps you misspelled it.`,
			},
			want: `/retep/synopsis/syntax{\T1\textbackslash retepCommonTable\{key\}\{before\}\{code\}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			line := strings.Join(tt.line, "")
			match := unknownKeyRegex.FindStringSubmatch(line)

			if match == nil {
				t.Fatal("No match found")
			}

			if match[pUnknownKeyName] != tt.want {
				t.Errorf("Key got %s expected %s\n", match[pUnknownKeyName], tt.want)
			}
		})
	}
}
