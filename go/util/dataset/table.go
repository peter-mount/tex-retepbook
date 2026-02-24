package dataset

import (
	"github.com/peter-mount/retep/go/util"
)

type DataTable []DataGroup

func (t DataTable) Size() int {
	return len(t)
}

func (t DataTable) IsEmpty() bool {
	return len(t) == 0
}

func (t DataTable) Get(i int) DataGroup {
	if i < 0 || i > len(t) {
		return nil
	}
	return t[i]
}

// appends a DataGroup into the DataTable handling groupings
func (b *builder[A]) addDataGroup() {
	if !b.group.IsEmpty() {
		b.table = append(b.table, b.group)
	}
	b.group = nil
}

func (b *builder[A]) Build() A {
	// Close off any open group
	b.addDataGroup()

	// Run Blanking if needed. Must be done at the very end otherwise the other tasks
	// will fail, e.g. grouping will break horribly
	b.runBlank()

	t := b.table
	b.table = nil

	if b.fullWidth {
		b.handler.SetStyle("table."+b.tableClass, width+":calc(100% - 0.6em);")
	}

	for _, c := range b.classes {
		c.build(b.handler.SetStyle)
	}

	return b.handler.PutDataSet(newDataSet[DataTable](
		t,
		b.template, util.JoinNonBlank(" ", b.class, b.tableClass),
		b.id,
		b.title, b.navTitle,
		b.headers.Keys()))
}
