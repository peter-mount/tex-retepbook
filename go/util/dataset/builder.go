package dataset

import (
	"github.com/peter-mount/retep/go/util"
)

type Builder interface {
	Template(s string) Builder
	Class(s string) Builder
	Title(s string) Builder

	// Header adds the specified header, if it doesn't already exist
	Header(s string) Builder

	// GroupBy will group by the specified columns
	GroupBy(col string, cols ...string) Builder

	// Blank column if it's the same as the preceding one
	Blank(col string) Builder

	// Merge column with if column col is identical. sep is the separator to use
	Merge(col, with, sep string) Builder

	// ExcludeDuplicate will exclude the row if all the supplied columns are identical
	ExcludeDuplicate(col string, cols ...string) Builder

	// Consume requests rows from a DataRowProvider
	Consume(p DataRowProvider) Builder

	// AddRow adds a DataRow
	AddRow(r DataRow) Builder

	// Build builds the final DataSet
	Build() *DataSet[DataTable]
}

type builder struct {
	template string
	class    string
	title    string
	headers  util.SequentialMap[string, int]

	groupOn int

	task task

	// DataTable being built
	group DataGroup
	table DataTable
}

func New() Builder {
	return &builder{}
}

func (b *builder) Template(s string) Builder {
	b.template = s
	return b
}

func (b *builder) Class(s string) Builder {
	b.class = s
	return b
}

func (b *builder) Title(s string) Builder {
	b.title = s
	return b
}

func (b *builder) Header(s string) Builder {
	b.header(s)
	return b
}

func (b *builder) header(s string) int {
	return b.headers.PutIfAbsent(s, func(s string) int {
		return b.headers.Size()
	})
}

func (b *builder) headerIds(s string, a []string) []int {
	var r []int
	r = append(r, b.header(s))
	for _, e := range a {
		r = append(r, b.header(e))
	}
	return r
}
