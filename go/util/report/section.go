package report

import (
	"strconv"
)

type Section interface {
	SetHeaders(h ...string) Section
	Align(i int, a Align) Section

	Separator() Section

	Append(l string, a ...string) Section
	AppendN(l string, v int) Section

	End() Report
}

type Align uint8

func (a Align) Class() string {
	i := int(a)
	if i < 0 || i >= len(alignClass) {
		i = 0
	}
	return alignClass[i]
}

const (
	AlignLeft Align = iota
	AlignRight
	AlignCenter
)

var (
	alignClass = []string{"left", "right", "center"}
)

type section struct {
	child
	Headers []string
	Lines   []*row
	align   []Align
}

func (r *report) Section(title string) Section {
	s := &section{
		child: child{
			Report: r,
			Title:  title,
		},
	}
	r.addChild(s)
	return s
}

func (s *section) Class() string {
	return "section"
}

func (s *section) ensureSpace(i int) {

	if s.HasHeaders() {
		// Ensure we have headers up to the requested column
		for i > len(s.Headers) {
			hi := len(s.Headers)
			h := "col" + strconv.Itoa(hi+1)
			s.Headers = append(s.Headers, h)
		}
	}

	for i > len(s.align) {
		s.align = append(s.align, AlignLeft)
	}
}

func (s *section) Align(i int, a Align) Section {
	s.ensureSpace(i)
	s.align[i] = a
	return s
}

func (s *section) GetAlign(i int) Align {
	if i >= 0 && i < len(s.align) {
		return s.align[i]
	}
	return AlignLeft
}

func (s *section) SetHeaders(h ...string) Section {
	s.Headers = h
	s.align = nil
	s.ensureSpace(len(h))
	return s
}

func (s *section) HasHeaders() bool {
	return len(s.Headers) > 0
}

func (s *section) addRow(r *row) {
	r.Section = s
	s.Lines = append(s.Lines, r)
}

func (s *section) Separator() Section {
	s.addRow(&row{Separator: true})
	return s
}

func (s *section) AppendN(l string, v int) Section {
	return s.Append(l, strconv.Itoa(v))
}

func (s *section) Append(l string, a ...string) Section {
	var columns []string
	columns = append(columns, l)
	columns = append(columns, a...)

	switch rl := len(s.Lines) - 1; {
	// First line or we already have columns in the previous row
	// then a new row
	case rl < 0,
		len(s.Lines[rl].Columns) > 0:
		s.addRow(&row{Columns: columns})

	// Last line marked as a separator so include content there
	case s.Lines[rl].Separator:
		s.Lines[rl].Columns = columns

	// Any other state a new row
	default:
		s.addRow(&row{Columns: columns})
	}

	s.ensureSpace(len(columns))

	return s
}

func (s *section) End() Report {
	return s.Report
}
