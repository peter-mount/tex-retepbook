package auxfile

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/cmd"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
)

var (
	pTocName    int
	pTocType    int
	pTocSection int
	pTocPage    int
	pTocTitle   int
	pTocTitle2  int
	tocRegex    = regex.New().
		//
		StartOfLine().
		Append(`\\@writefile`).
		// Toc type e.g. toc, lof, loc etc
		Append(`\{`).Group(&pTocName).Append(`[^}]+`).End().Append(`\}`).
		Append(`\{\\contentsline`).
		WhiteSpace().
		// section type, part chapter etc
		Append(`\{`).Group(&pTocType).Append(`[^\}]+`).End().Append(`\}`).
		// ---------
		// Title
		Append(`\{`).
		Group(nil).
		Append(`\\nonumberline`).WhiteSpace().
		Or().
		Append(`\\numberline`).WhiteSpace().
		Append(`\{`).Group(&pTocSection).Append(`[^\}]+`).End().Append(`\}`).
		Or().
		End().
		// Where the title is in {}
		OptionalGroup(nil).Append(`\{`).Group(&pTocTitle2).Append(`[^\}]+`).End().Append(`\}`).End().
		// Normal case of plain title
		Group(&pTocTitle).Append(`[^\}]+`).End().
		Append(`\}`).
		// ---------
		//
		Append(`\{`).Group(&pTocPage).Append(`[^\}]+`).End().Append(`\}`).
		//
		MustCompile()

	TocColumns = []string{"Type", "Section", "Page", "Title"}
)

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

func createToc(i int, s string) *TocEntry {
	match := tocRegex.FindStringSubmatch(s)
	if match == nil {
		return nil
	}

	return &TocEntry{
		LineNo:  i,
		Name:    match[pTocName],
		Type:    match[pTocType],
		Section: match[pTocSection],
		Page:    match[pTocPage],
		Title:   util.JoinNonBlank("", match[pTocTitle], match[pTocTitle2]),
	}
}

func newToc(ctx context.Context) error {
	aux := GetAux(ctx)

	if toc := createToc(aux.LineNo(), aux.Line()); toc != nil {
		if cmd.IsVerbose() {
			aux.Printf("NewToc %v", toc)
		}

		aux.Toc.Replace(toc.Name, func(key string, u util.List[*TocEntry]) util.List[*TocEntry] {
			u.Add(toc)
			return u
		})
	}

	return nil
}
