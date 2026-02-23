package idxfile

import (
	"context"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"slices"
	"strings"
)

var (
	pIndexEntryName int
	pIndexEntrySpec int
	pIndexEntryPage int
	indexEntryRegex = regex.New().
		//
		StartOfLine().
		Append(`\\indexentry`).
		OptionalSquare(&pIndexEntryName).
		Append(`\{`).
		Group(&pIndexEntrySpec).Append(`.+`).End().
		Append(`\}`).
		Brace(&pIndexEntryPage).
		EndOfLine().
		MustCompile()
)

type Entry struct {
	Name string // Index name
	Spec string // Spec
	Page string // Page number
}

func newIndexEntry(s string) *Entry {
	match := indexEntryRegex.FindStringSubmatch(s)
	if match == nil {
		return nil
	}

	e := &Entry{
		Name: match[pIndexEntryName],
		Spec: match[pIndexEntrySpec],
		Page: match[pIndexEntryPage],
	}
	return e
}

func (e *Entry) Encode() *IndexRow {
	r := &IndexRow{
		Row: make([]string, 5),
	}

	// FIXME this doesn't handle "| escaping
	ref := ""
	a := strings.SplitN(e.Spec, "|", 2)
	if len(a) == 2 {
		ref = a[1]

		// remove hyperxindexformat{...} wrapper
		ref, _ = util.ExtractContent(ref, "hyperxindexformat{", "}")

		// remove hyperpage
		if ref == "hyperpage" {
			ref = ""
		}

		// Strip leading \
		if util.HasPrefix(ref, `\`) {
			ref = ref[1:]
		}
	}

	s := a[0]
	s = strings.ReplaceAll(s, `"@`, "&64;")

	// FIXME this doesn't handle "! escaping
	r.Row = strings.SplitN(s, "!", 3)
	// Ensure we have 3 levels
	for len(r.Row) < 3 {
		r.Row = append(r.Row, "")
	}

	// append page & reference
	r.Row = append(r.Row, e.Page, ref)

	s = sortKey(r.Row[0])
	if s != "" {
		g := s[0]
		switch {
		case g >= 'a' && g <= 'z',
			g >= 'A' && g <= 'Z':
			r.Group = strings.ToUpper(string(g))
			r.Seq = int(r.Group[0] - 'A')
		case g >= '0' && g <= '9':
			r.Group = "Numbers"
			r.Seq = -1
		default:
			r.Group = "Symbols"
			r.Seq = -2
		}
	}

	// Init Class to be "" for each entry in r.Row
	r.Class = slices.Repeat([]string{""}, len(r.Row))

	return r
}

func parseIndexEntry(ctx context.Context) error {
	idx := GetIndex(ctx)

	e := newIndexEntry(idx.curLine)
	if e != nil {
		idx.AddEntry(e)
	}

	return nil
}
