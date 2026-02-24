package auxfile

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"github.com/peter-mount/retep/go/util/regex"
	"strings"
)

var (

	// Handles initial matching, leaving the section and title fields undetected
	pTocName       int
	pTocType       int
	pTocTemp1      int
	pTocPage       int
	tocPrefixRegex = regex.New().
		//
		StartOfLine().
		Append(`\\@writefile`).
		// Toc type e.g. toc, lof, loc etc
		Append(`\{`).Group(&pTocName).Append(`[^}]+`).End().Append(`\}`).
		Append(`\{\\contentsline`).
		WhiteSpace().
		// section type, part chapter etc
		Append(`\{`).Group(&pTocType).Append(`[^\}]+`).End().Append(`\}`).
		Group(&pTocTemp1).Append(`.+`).End().
		// Page number
		Append(`\{`).Group(&pTocPage).Append(`[^\}]+`).End().Append(`\}`).
		// Unused parameter
		Append(`\{`).Group(nil).Append(`[^\}]+`).End().Append(`\}`).
		// macros at end of line
		Append(`[^\}]*\}`).
		EndOfLine().
		//
		MustCompile()

	pTocSection       int
	pTocSectionRemain int
	tocSectionRegex   = regex.New().
		//
		OptionalGroup(nil).
		Append(`\{`).Group(&pTocSection).Append(`[^\}]+`).End().Append(`\}`).
		End().
		Group(&pTocSectionRemain).Append(`.*`).End().
		//
		MustCompile()

	tocCommonTitles = map[string]string{
		"toc": tocTitle,
		"lof": "List of Figures",
		"lol": "List of Listings",
		"lot": "List of Tables",
	}
)

const (
	tocTitle = "Table of Contents"
)

func createToc(i int, s string) *TocEntry {
	match := tocPrefixRegex.FindStringSubmatch(s)
	if match == nil {
		return nil
	}

	t := &TocEntry{
		LineNo: i,
		Name:   match[pTocName],
		Type:   match[pTocType],
		Page:   match[pTocPage],
	}

	s, _ = util.ExtractContent(match[pTocTemp1], "{", "}")
	switch {
	case strings.HasPrefix(s, `\nonumberline`):
		s = strings.TrimPrefix(s, `\nonumberline`)

	case strings.HasPrefix(s, `\numberline`):
		s = strings.TrimPrefix(s, `\numberline`)
	}
	s = strings.TrimSpace(s)

	match = tocSectionRegex.FindStringSubmatch(s)
	if match == nil {
		return nil
	}

	t.Section = match[pTocSection]
	t.Title, _ = util.ExtractContent(match[pTocSectionRemain], "{", "}")

	return t
}

type TocEntry struct {
	LineNo  int    // line no in aux file
	Name    string // Name of toc
	Type    string // part, chapter, etc
	Section string // 1.2.3 etc
	Page    string // Page number
	Title   string // title
	str     string
}

func (t *TocEntry) String() string {
	if t.str == "" {
		t.str = fmt.Sprintf("TocEntry[%d,%s,%s,section %q,page %q,title %q]",
			t.LineNo,
			t.Name, t.Type,
			t.Section, t.Page,
			t.Title,
		)
	}
	return t.str
}

func newToc(ctx context.Context) error {
	aux := GetAux(ctx)

	if toc := createToc(aux.LineNo(), aux.Line()); toc != nil {
		aux.addToc(toc)
	}

	return nil
}

func (a *Aux) addToc(toc *TocEntry) {
	if util.IsVerbose() {
		a.Printf("NewToc %v", toc)
	}

	a.toc.PutIfAbsent(toc.Name, func(_ string) util.List[*TocEntry] {
		fileName := a.fileName
		if !strings.Contains(fileName, "-") {
			fileName = util.ReplaceExt(fileName, "."+toc.Name)
		}

		// Ensure we have it
		a.global.GetFile(fileName).
			SetFileType(state.TocFileType)

		return make(util.List[*TocEntry], 0)
	})

	a.toc.Replace(toc.Name, func(key string, u util.List[*TocEntry]) util.List[*TocEntry] {
		u.Add(toc)
		return u
	})

}

func (a *Aux) closeToc() {
	g := a.report.Group(tocGroup)
	_ = a.toc.ForEach(func(k string, v util.List[*TocEntry]) error {
		title := tocCommonTitles[k]
		if title == "" {
			title = k
		}
		fmt.Println("toc", k, title, len(v))
		if len(v) > 0 {
			g.AddDataSet().
				FullWidth().
				Template("stringMultiRow").
				Class("toc").
				Title(title).
				Style("Type").CellWidth(8).End().
				Style("Section").CellWidth(5).End().
				Style("Page").CellWidth(3).AlignRight().End().
				Header("Title").
				Consume(func(consumer dataset.DataRowConsumer) {
					for _, e := range v {
						consumer(e.Type, e.Section, e.Page, e.Title)
					}
				}).
				Build()
		}
		//g.Add(dataset.NewDataSet(v, "toc", "toc", title))
		return nil
	})
}
