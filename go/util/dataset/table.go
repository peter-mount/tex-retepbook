package dataset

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
func (b *builder) addDataGroup() {
	if !b.group.IsEmpty() {
		b.table = append(b.table, b.group)
	}
	b.group = nil
}

func (b *builder) Build() *DataSet[DataTable] {
	// Close off any open group
	b.addDataGroup()

	t := b.table
	b.table = nil

	return newDataSet[DataTable](t, b.template, b.class, b.title, b.headers.Keys())
}
