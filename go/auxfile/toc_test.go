package auxfile

import (
	"fmt"
	"reflect"
	"strconv"
	"testing"
)

func Test_createToc(t *testing.T) {
	fmt.Println(tocRegex)
	tests := []struct {
		line    string
		toctype string
		want    *TocEntry
	}{
		{
			line: `\@writefile{toc}{\contentsline {chapter}{Dedication}{iii}{Doc-Start}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "chapter", Page: "iii", Title: "Dedication"},
		},
		{
			line: `\@writefile{toc}{\contentsline {chapter}{\nonumberline Contents}{v}{chapter*.1}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "chapter", Page: "v", Title: "Contents"},
		},
		{
			line: `\@writefile{toc}{\contentsline {chapter}{\nonumberline Nomenclature}{xxi}{chapter*.2}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "chapter", Page: "xxi", Title: "Nomenclature"},
		},
		{
			line: `\@writefile{toc}{\contentsline {chapter}{\nonumberline Acknowledgements}{xxv}{chapter*.3}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "chapter", Page: "xxv", Title: "Acknowledgements"},
		},
		{
			line: `\@writefile{toc}{\contentsline {chapter}{\numberline {1}Overview}{1}{chapter.1}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "chapter", Section: "1", Page: "1", Title: "Overview"},
		},
		{
			line: `\@writefile{toc}{\contentsline {section}{\numberline {1.1}Core}{1}{section.1.1}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "section", Section: "1.1", Page: "1", Title: "Core"},
		},
		{
			line: `\@writefile{toc}{\contentsline {section}{\numberline {1.2}Utilities}{1}{section.1.2}\protected@file@percent }`,
			want: &TocEntry{Name: "toc", Type: "section", Section: "1.2", Page: "1", Title: "Utilities"},
		},
		//{
		//	line: `@writefile{lol}{\contentsline {lstlisting}{\numberline {3.3}{\ignorespaces Example of \textbackslash frontmatter}}{14}{lstlisting.3.3}\protected@file@percent }`,
		//	want: &TocEntry{Name: "lol", Type: "lstlisting", Section: "3.3", Page: "14", Title: `\ignorespaces Example of \textbackslash frontmatter`},
		//},
	}
	for ti, tt := range tests {
		t.Run(strconv.Itoa(ti), func(t *testing.T) {
			got := createToc(0, tt.line)

			if got == nil {
				t.Fatalf("nil returned for TocEntry for:\n%s", tt.line)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("scanToc() = %v, want %v", got, tt.want)
			}
		})
	}
}
