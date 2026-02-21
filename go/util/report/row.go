package report

type row struct {
	Section   *section
	Columns   []string
	Separator bool
}

func (l *row) Size() int {
	return len(l.Columns)
}

func (l *row) Class() string {
	if l.Separator {
		return "sep"
	}
	return "row"
}

func (l *row) CellClass(i int) string {
	return l.Section.GetAlign(i).Class()
}
