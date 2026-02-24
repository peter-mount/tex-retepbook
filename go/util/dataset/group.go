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

func (g DataGroup) GetFirst() DataRow {
	if len(g) > 0 {
		return g[0]
	}
	return nil
}

func (g DataGroup) GetLast() DataRow {
	if l := len(g) - 1; l >= 0 {
		return g[l]
	}
	return nil
}

// AddRow adds DataRow to the table.
func (b *builder[A]) AddRow(r DataRow) Builder[A] {
	ignoreRow := false

	if !b.group.IsEmpty() {
		ignoreRow = b.groupBy.Do(r)
	}

	if !ignoreRow {
		b.group = append(b.group, r)
	}

	return b
}
