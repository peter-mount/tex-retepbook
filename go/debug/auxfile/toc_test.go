package auxfile

import (
	"fmt"
	"reflect"
	"testing"
)

func Test_createToc(t *testing.T) {
	tests := []struct {
		name string
		line string
		want *TocEntry
	}{
		{
			name: "plain title",
			line: `\@writefile{toc}{\contentsline {chapter}{Dedication}{iii}{Doc-Start}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "chapter", Page: "iii", Title: "Dedication"},
		},
		{
			name: "nonumberline plain",
			line: `\@writefile{toc}{\contentsline {chapter}{\nonumberline Contents}{v}{chapter*.1}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "chapter", Page: "v", Title: "Contents"},
		},
		{
			name: "nonumberline plain",
			line: `\@writefile{toc}{\contentsline {chapter}{\nonumberline Nomenclature}{xxi}{chapter*.2}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "chapter", Page: "xxi", Title: "Nomenclature"},
		},
		{
			name: "nonumberline plain",
			line: `\@writefile{toc}{\contentsline {chapter}{\nonumberline Acknowledgements}{xxv}{chapter*.3}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "chapter", Page: "xxv", Title: "Acknowledgements"},
		},
		{
			name: "numberline plain",
			line: `\@writefile{toc}{\contentsline {chapter}{\numberline {1}Overview}{1}{chapter.1}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "chapter", Section: "1", Page: "1", Title: "Overview"},
		},
		{
			name: "numberline plain",
			line: `\@writefile{toc}{\contentsline {section}{\numberline {1.1}Core}{1}{section.1.1}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "section", Section: "1.1", Page: "1", Title: "Core"},
		},
		{
			name: "numberline plain",
			line: `\@writefile{toc}{\contentsline {section}{\numberline {1.2}Utilities}{1}{section.1.2}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "section", Section: "1.2", Page: "1", Title: "Utilities"},
		},
		{
			name: "numberline complex",
			line: `\@writefile{lol}{\contentsline {lstlisting}{\numberline {3.1}{\ignorespaces A basic \TeX \ book}}{8}{lstlisting.3.1}\protected@file@percent }`,
			want: &TocEntry{Name: "lol", Type: "lstlisting", Section: "3.1", Page: "8", Title: `\ignorespaces A basic \TeX \ book`},
		},
		{
			name: "numberline complex",
			line: `\@writefile{lol}{\contentsline {lstlisting}{\numberline {3.3}{\ignorespaces Example of \textbackslash frontmatter}}{14}{lstlisting.3.3}\protected@file@percent }`,
			want: &TocEntry{Name: "lol", Type: "lstlisting", Section: "3.3", Page: "14", Title: `\ignorespaces Example of \textbackslash frontmatter`},
		},
	}
	for ti, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := createToc(0, tt.line)

			switch {
			case got == nil:
				t.Errorf("nil returned for TocEntry for:\n%s", tt.line)

			case !reflect.DeepEqual(got, tt.want):
				t.Errorf("scanToc() = %v, want %v", got, tt.want)
			}

			// If we failed add detail to output to help debugging it
			if t.Failed() {
				fmt.Printf("Test %d failed:\n%s\n", ti, tt.line)
			}
		})
	}
}
