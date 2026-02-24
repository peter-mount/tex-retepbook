package dataset

type DataGroup []DataRow

func (g DataGroup) Size() int {
	return len(g)
}

func (g DataGroup) IsEmpty() bool {
	return len(g) == 0
}

func (g DataGroup) Get(i int) DataRow {
	if i < 0 || i > len(g) {
		return nil
	}
	return g[i]
}

// AddRow adds DataRow to the table.
func (b *builder) AddRow(r DataRow) Builder {
	// Start a new group if groupOn field differs
	if !b.group.IsEmpty() && b.group.Get(0).Get(b.groupOn) != r.Get(b.groupOn) {
		b.addDataGroup()
	}

	b.group = append(b.group, r)

	return b
}
