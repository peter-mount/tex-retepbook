package dataset

import "github.com/peter-mount/retep/go/util"

type DataSet[V any] struct {
	Id       string // Generated id
	Class    string
	Title    string   // Title
	NavTitle string   // NavTitle
	Headers  []string // Column headers
	Template string   // Template name for content
	Data     V        // Underlying data, template specific
	Size     int      // Size of dataset
}

func NewDataSet[V any](data V, template, class, title string, headers ...string) *DataSet[V] {
	return newDataSet(data, template, class, util.GenID(title), title, title, headers)
}

func newDataSet[V any](data V, template, class, id, title, navTitle string, headers []string) *DataSet[V] {
	return &DataSet[V]{
		Id:       id,
		Class:    class,
		Title:    title,
		NavTitle: navTitle,
		Headers:  headers,
		Template: template,
		Data:     data,
		Size:     util.Size(data),
	}
}

type DataTableConfig struct {
	// GroupOn column to group on, defaults to 0
	GroupOn int

	// BlankCols columns to blank if previous row is identical
	BlankCols []int

	// MergeCols columns to merge, e.g. page numbers
	MergeCols []int
	// MergeSep separator for merged cols
	MergeSep string
}

func CompressDataTable(c DataTableConfig, l DataGroup) DataTable {
	var r DataTable
	var g DataGroup
	for _, e := range l {
		// If first field differs then start a new group
		if !g.IsEmpty() && g[0][c.GroupOn] != e[c.GroupOn] {
			r = append(r, g)
			g = nil
		}

	}

	// Append last non-empty group
	if !g.IsEmpty() {
		r = append(r, g)
	}

	return r
}
