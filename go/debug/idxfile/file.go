package idxfile

import (
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"sort"
	"strconv"
	"strings"
)

// File Index file
type File struct {
	file    *state.File // File containing index
	name    string      // Name of index
	id      string
	entries util.List[*Entry]
}

func (f *File) Name() string {
	return f.name
}

func (f *File) Id() string {
	return f.id
}

func (i *Index) NewFile(indexName string) *File {
	fileName := i.fileName
	if !strings.Contains(fileName, "-") {
		fileName = util.ReplaceExt(fileName, "-"+indexName+".idx")
	}

	file := i.global.GetFile(fileName)

	return &File{
		name: indexName,
		file: file,
		id:   util.GenRef(file.FileName()),
	}
}

type IndexRow struct {
	Seq   string
	Group string
	Row   []string
	Class []string
}

func (i *Index) closeIndex() {
	g := i.report.Group(indicesGroup)
	_ = i.indices.ForEach(func(name string, file *File) error {
		r := genIndex(file)

		// Rename the job name index as the main one
		title := name
		if name == i.state.PackageName {
			title = mainIndexTitle
		}
		g.Add(dataset.NewDataSet(r, "index", "index", title))

		return nil
	})
}

func genIndex(file *File) [][]*IndexRow {
	var r []*IndexRow
	_ = file.entries.ForEach(func(e *Entry) error {
		r = append(r, e.Encode())
		return nil
	})

	r = sortIndex(r)
	r = mergePagesByRef(r)

	result := groupIndexBySeq(r)
	result = markDuplicatedColumns(result)

	return result
}

func sortIndex(r []*IndexRow) []*IndexRow {
	// Sort so each cell by seq, index, subindex, subsubindex then page. Text is case-insensitively sorted
	// whilst seq and page are numeric.
	sort.SliceStable(r, func(i, j int) bool {
		ri, rj := r[i], r[j]
		switch {
		case ri.Seq < rj.Seq:
			return true

		case ri.Seq > rj.Seq:
			return false

		default:
			// Same seq so sort by index, subindex, subsubindex, ref then page
			for _, b := range []int{0, 1, 2, 4, 3} {
				c := ri.Row[b]
				d, e := strings.ToLower(sortKey(c)), strings.ToLower(sortKey(rj.Row[b]))
				switch {
				case b == 3:
					dn, de := strconv.Atoi(d)
					en, ee := strconv.Atoi(e)
					switch {
					// no errors so sort by page number
					case de == nil && ee == nil:
						return dn < en
						// de ok,  d before e regardless of ee status
					case de == nil:
						return true
						// de not ok, so put e first
					default:
						return false
					}
				case d < e:
					return true
				case d > e:
					return false
					// default go to next iteration
				}
			}
		}
		// At this point both rows are identical
		return true
	})

	// Now remove the sort keys
	for _, row := range r {
		for c, a := range row.Row {
			row.Row[c] = indexText(a)
		}
	}

	return r
}

func mergePagesByRef(r []*IndexRow) []*IndexRow {
	var nr []*IndexRow
	var lastRow *IndexRow

	// Merge pages by ref
	for _, e := range r {
		if lastRow == nil {
			lastRow = e
		} else {
			if e.Row[0] == lastRow.Row[0] &&
				e.Row[1] == lastRow.Row[1] &&
				e.Row[2] == lastRow.Row[2] &&
				e.Row[4] == lastRow.Row[4] {
				lastRow.Row[3] = util.Join(", ", lastRow.Row[3], e.Row[3])
			} else {
				nr = append(nr, e)
				lastRow = e
			}
		}
	}

	return nr
}

func groupIndexBySeq(r []*IndexRow) [][]*IndexRow {
	var result [][]*IndexRow

	// Group into seq
	lastSeq := ""
	var group []*IndexRow
	for _, e := range r {
		if lastSeq != e.Seq {
			lastSeq = e.Seq
			if group != nil {
				result = append(result, group)
			}
			group = nil
		}
		group = append(group, e)
	}
	if group != nil {
		result = append(result, group)
	}

	return result
}

func markDuplicatedColumns(result [][]*IndexRow) [][]*IndexRow {
	// Now mark duplicated columns, e.g. so we group entries together
	for _, group := range result {
		// Work out blank entries
		gl := len(group) - 1
		for i := gl; i > 0; i-- {
			a, b := group[i-1], group[i]
			ar, br := a.Row, b.Row
			ac, bc := a.Class, b.Class
			for c := 0; c < 3; c++ {
				if ar[c] == br[c] {
					br[c] = ""
					bc[c] = ""
					ac[c] = "sep"

					// If next rows entry is not "" then sep it as well
					// Ensures we end the current entry
					if (i+1) < gl && group[i+1].Row[c] != "" {
						group[i+1].Class[c] = "sep"
					}
				}

			}
		}

		// Cascade classes towards the right, so if index is set then all to the right are set
		for i := 1; i < len(group); i++ {
			a := group[i]
			ac := a.Class
			// Set class if preceding cell is set
			for c := 1; c < len(ac); c++ {
				if ac[c-1] != "" {
					ac[c] = ac[c-1]
				}
			}
			// for 0, 1 & 2 only set the left most one as the others are div's so show indented on same row
			for c := 2; c > 0; c-- {
				if ac[c-1] != "" {
					ac[c] = ""
				}
			}
		}

		// Clear class on first entry
		for i := 0; i < len(group[0].Class); i++ {
			group[0].Class[i] = ""
		}
	}

	return result
}

func sortKey(s string) string {
	i := strings.Index(s, "@")
	switch {
	// No @ so the entire string
	case i == -1:
		return s

	// special case, starts with @ so use everything after it
	case i == 0:
		return s[1:]

	// the sort keys is that before @
	default:
		return s[:i]
	}
}

func indexText(s string) string {
	if i := strings.Index(s, "@"); i > -1 {
		s = s[i+1:]
	}
	s = strings.ReplaceAll(s, "&64;", "@")
	return s
}
