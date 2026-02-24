package dataset

type DataRow []string

func (r DataRow) Size() int {
	return len(r)
}

func (r DataRow) IsEmpty() bool {
	return len(r) == 0
}

func (r DataRow) Get(i int) string {
	if i < 0 || i > len(r) {
		return ""
	}
	return r[i]
}
