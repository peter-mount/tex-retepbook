package dataset

type DataRow []string

func (r DataRow) Size() int {
	return len(r)
}

func (r DataRow) IsEmpty() bool {
	return len(r) == 0
}

func (r DataRow) Get(i int) string {
	if r.Contains(i) {
		return r[i]
	}
	return ""
}

func (r DataRow) Contains(i int) bool {
	return i >= 0 && i < len(r)
}

// DataRowConsumer consumes data from a provider.
type DataRowConsumer func(s ...string)

// DataRowProvider will pass rows to DataRowConsumer
type DataRowProvider func(consumer DataRowConsumer)

func (b *builder[A]) Consume(p DataRowProvider) Builder[A] {
	p(func(s ...string) {
		b.AddRow(s)
	})
	return b
}
