package dataset

import (
	"github.com/peter-mount/retep/go/util"
)

type Builder[A any] interface {
	Template(s string) Builder[A]
	Class(s string) Builder[A]

	Title(s string) Builder[A]
	NavTitle(s string) Builder[A]

	FullWidth() Builder[A]

	// Header adds the specified header, if it doesn't already exist
	Header(s string) Builder[A]

	Style(s string) Style[A]

	// GroupBy will group by the specified columns
	GroupBy(col string, cols ...string) Builder[A]

	// Blank column if it's the same as the preceding one
	Blank(col string) Builder[A]

	// Merge column with if column col/cols is identical. sep is the separator to use
	Merge(with, sep, col string, cols ...string) Builder[A]

	// ExcludeDuplicate will exclude the row if all the supplied columns are identical
	ExcludeDuplicate(col string, cols ...string) Builder[A]

	// Consume requests rows from a DataRowProvider
	Consume(p DataRowProvider) Builder[A]

	// AddRow adds a DataRow
	AddRow(r DataRow) Builder[A]

	// Build builds the final DataSet
	Build() A
}

type builder[A any] struct {
	handler    Handler[A]
	template   string
	class      string
	title      string
	navTitle   string
	id         string
	tableClass string
	headers    util.SequentialMap[string, int]
	classes    []*style[A]

	fullWidth bool

	groupBy task
	blank   task
	//task task

	// DataTable being built
	group DataGroup
	table DataTable
}

func New[A any](handler Handler[A]) Builder[A] {
	return &builder[A]{
		handler: handler,
	}
}

type Handler[A interface{}] interface {
	PutDataSet(any) A
	SetStyle(string, string)
}

func (b *builder[A]) Template(s string) Builder[A] {
	b.template = s
	return b
}

func (b *builder[A]) Class(s string) Builder[A] {
	b.class = s
	return b
}

func (b *builder[A]) Title(s string) Builder[A] {
	b.title = s
	b.id = util.GenID(b.title)
	b.tableClass = "ds" + b.id
	return b.NavTitle(s)
}

func (b *builder[A]) NavTitle(s string) Builder[A] {
	b.navTitle = s
	return b
}

func (b *builder[A]) Header(s string) Builder[A] {
	b.header(s)
	return b
}

func (b *builder[A]) header(s string) int {
	return b.headers.PutIfAbsent(s, func(s string) int {
		i := b.headers.Size()

		// Ensure b.classes has the same size
		for len(b.classes) <= i {
			b.classes = append(b.classes, nil)
		}

		return i
	})
}

func (b *builder[A]) headerIds(s string, a []string) []int {
	var r []int
	r = append(r, b.header(s))
	for _, e := range a {
		r = append(r, b.header(e))
	}
	return r
}
