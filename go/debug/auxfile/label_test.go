package auxfile

import (
	"fmt"
	"testing"
)

func Test_createLabel(t *testing.T) {
	fmt.Println(labelRegex)

	tests := []struct {
		name string
		line string
		ref  string
		sect string
		page string
		text string
	}{
		{
			line: `\newlabel{retep:book:acknowledgements}{{}{xxv}{Acknowledgements}{chapter*.3}{}}`,
			ref:  "retep:book:acknowledgements",
			page: "xxv",
			text: "Acknowledgements",
		},
		{
			line: `\newlabel{retep:book}{{2}{5}{retepbook class}{chapter.2}{}}`,
			ref:  "retep:book",
			sect: "2",
			page: "5",
			text: "retepbook class",
		},
		{
			line: `\newlabel{retep:book:structure}{{3}{7}{Book Structure}{chapter.3}{}}`,
			ref:  "retep:book:structure",
			sect: "3",
			page: "7",
			text: "Book Structure",
		},
		{
			line: `\newlabel{7@vr}{{}{8}}`,
			ref:  "7@vr",
			page: "8",
		},
		{
			line: `\newlabel{retep:book:structure:newbook}{{3.1}{8}{A basic \TeX \ book}{lstlisting.3.1}{}}`,
			ref:  "retep:book:structure:newbook",
			sect: "3.1",
			page: "8",
			text: "A basic \\TeX \\ book",
		},
	}
	for ti, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			label := createLabel(ti, tt.line)

			if label == nil {
				t.Fatalf("newlabel returned nil\n%s\n", tt.line)
			}

			if tt.ref != label.Ref {
				t.Errorf("Ref expected %q got %q", tt.ref, label.Ref)
			}

			if tt.sect != label.Section {
				t.Errorf("Section expected %q got %q", tt.sect, label.Section)
			}

			if tt.page != label.Page {
				t.Errorf("Page expected %q got %q", tt.page, label.Page)
			}

			if tt.text != label.Text {
				t.Errorf("Text expected %q got %q", tt.text, label.Text)
			}

		})
	}
}
