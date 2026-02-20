package util

import (
	"bytes"
	"strconv"
	"strings"
)

type Report interface {
	Section(title string) ReportSection

	CounterSection(title, label string, c Counter, counterType CounterType) Report

	AlternateSection(title string, f func(ReportSection)) Report

	Write(w *Writer)
	WriteToFile(string) error
	String() string
}

type ReportSection interface {
	Headers(h ...string) ReportSection
	SetLeft(i int) ReportSection

	Separator() ReportSection

	Append(l string, a ...string) ReportSection
	AppendN(l string, v int) ReportSection

	End() Report
	write(w *Writer)
}

func NewReport() Report {
	return &report{}
}

type report struct {
	sections []ReportSection
}

func (r *report) Write(w *Writer) {
	for _, sec := range r.sections {
		sec.write(w)
	}
}

func (r *report) WriteToFile(fileName string) error {
	w, err := NewWriter(fileName)
	if err != nil {
		return err
	}
	defer w.Close()

	r.Write(w)

	return w.Error()
}

func (r *report) String() string {
	var buf bytes.Buffer
	r.Write(NewIoWriter(&buf))
	return buf.String()
}

type CounterType uint8

const (
	CounterNone  CounterType = iota
	CounterTotal CounterType = 1 << (iota - 1)
	CounterCount
)

func (r *report) CounterSection(title, label string, c Counter, counterType CounterType) Report {
	var section ReportSection

	total := 0

	_ = c.ForEach(func(s string, i int) error {
		if section == nil {
			section = r.Section(title).
				Headers(label, "Count").
				SetLeft(0)
		}

		section.AppendN(s, i)
		total += i

		return nil
	})

	if section != nil {
		if counterType != CounterNone {
			section.Separator()
		}

		if (counterType & CounterCount) != 0 {
			section.AppendN("Count", c.Size())
		}

		if (counterType & CounterTotal) != 0 {
			section.AppendN("Total", total)
		}

		section.End()
	}

	return r
}

func (r *report) AlternateSection(title string, f func(ReportSection)) Report {
	if f != nil {
		s := r.Section(title)
		defer s.End()
		f(s)
	}
	return r
}

func (r *report) Section(title string) ReportSection {
	s := &reportSection{
		report: r,
		title:  title,
	}
	r.sections = append(r.sections, s)
	return s
}

type reportSection struct {
	report  *report
	title   string
	headers []string
	lines   [][]string
	widths  []int
	left    []string
}

func (s *reportSection) ensureSpace(i int, str string) {
	l := len(str)

	if s.hasHeaders() {
		// Ensure we have headers up to the requested column
		for i >= len(s.headers) {
			hi := len(s.headers)
			h := "col" + strconv.Itoa(hi+1)
			s.headers = append(s.headers, h)
			s.left = append(s.left, "")
			s.ensureSpaceInner(hi, len(h))
		}
	}

	s.ensureSpaceInner(i, l)
}

func (s *reportSection) ensureSpaceInner(i, l int) {
	for i >= len(s.widths) {
		s.widths = append(s.widths, 0)
	}
	s.widths[i] = max(s.widths[i], l)
}

func (s *reportSection) SetLeft(i int) ReportSection {
	for len(s.left) <= i {
		s.left = append(s.left, "")
	}
	s.left[i] = "-"
	return s
}

func (s *reportSection) Headers(h ...string) ReportSection {
	s.headers = h
	s.left = nil
	for i, hdr := range h {
		s.left = append(s.left, "")
		s.ensureSpace(i, hdr)
	}
	return s
}

func (s *reportSection) hasHeaders() bool {
	return len(s.headers) > 0
}

func (s *reportSection) Separator() ReportSection {
	s.lines = append(s.lines, []string{})
	return s
}

func (s *reportSection) writef(w *Writer, format string, l []string) {
	var a []any
	for _, e := range l {
		a = append(a, e)
	}

	w.Writef(format, a...)
	w.Writeln()
}

func (s *reportSection) write(w *Writer) {
	if len(s.lines) == 0 {
		return
	}

	// Form format and separator for each column
	var fa, sa []string
	for i, e := range s.widths {
		align := ""
		if i < len(s.left) {
			align = s.left[i]
		}

		l := strconv.Itoa(e)
		fa = append(fa, "%"+align+l+"."+l+"s")
		sa = append(sa, strings.Repeat("-", e))
	}

	// Merge, only including column separators if we have more than 1 column
	var format, sep string
	switch len(s.widths) {
	case 0:
		return
	case 1:
		format = fa[0]
		sep = sa[0]

	default:
		format = "| " + strings.Join(fa, " | ") + " |"
		sep = "+-" + strings.Join(sa, "-+-") + "-+"
	}

	w.Writeln()
	w.Writeln(s.title)

	if s.hasHeaders() {
		w.Writeln(sep)
		s.writef(w, format, s.headers)
	}

	w.Writeln(sep)
	for _, l := range s.lines {
		if len(l) == 0 {
			w.Writeln(sep)
		} else {
			s.writef(w, format, l)
		}
	}
	w.Writeln(sep)
}

func (s *reportSection) AppendN(l string, v int) ReportSection {
	return s.Append(l, strconv.Itoa(v))
}

func (s *reportSection) Append(l string, a ...string) ReportSection {
	var line []string
	line = append(line, l)
	line = append(line, a...)

	s.lines = append(s.lines, line)

	for i, e := range line {
		s.ensureSpace(i, e)
	}
	return s
}

func (s *reportSection) End() Report {
	return s.report
}
