package util

import (
	"bytes"
	"strconv"
	"strings"
)

type Report interface {
	Section(title string) ReportSection
	CounterSection(title, label string, c Counter) Report

	AlternateSection(title string, f func(ReportSection)) Report

	Write(w *Writer)
	WriteToFile(string) error
	String() string
}

type ReportSection interface {
	Headers(h ...string) ReportSection
	Separator() ReportSection

	Append(l, v string, a ...string) ReportSection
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

func (r *report) CounterSection(title, label string, c Counter) Report {
	var section ReportSection

	total := 0

	_ = c.ForEach(func(s string, i int) error {
		if section == nil {
			section = r.Section(title).
				Headers(label, "Count")
		}

		section.AppendN(s, i)
		total += i

		return nil
	})

	if section != nil {
		section.Separator().
			AppendN("Total", total).
			End()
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
}

func (s *reportSection) ensureSpace(i int, str string) {
	l := len(str)

	// Ensure we have a header, if enables
	if lh := len(s.headers); lh > 0 && i >= lh {
		h := "col" + strconv.Itoa(i+1)
		s.headers = append(s.headers, h)
		l = max(l, len(h))
	}

	// Increase width slice or update
	if i >= len(s.widths) {
		s.widths = append(s.widths, l)
	} else {
		s.widths[i] = max(s.widths[i], l)
	}

}

func (s *reportSection) Headers(h ...string) ReportSection {
	s.headers = h
	for i, hdr := range h {
		s.ensureSpace(i, hdr)
	}
	return s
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
	var format, sep string
	for _, e := range s.widths {
		l := strconv.Itoa(e)
		format = format + "| %" + l + "." + l + "s "
		sep = sep + "+" + strings.Repeat("-", e+2)
	}
	format = format + "|"
	sep = sep + "+"

	w.Writeln()
	w.Writeln(s.title)

	lh, ll := len(s.headers) > 0, len(s.lines) > 0

	switch {
	case lh && ll:
		w.Writeln(sep)
		s.writef(w, format, s.headers)
		w.Writeln(sep)
		s.writeLines(format, sep, w)
		w.Writeln(sep)
	case ll:
		w.Writeln(sep)
		s.writeLines(format, sep, w)
		w.Writeln(sep)
	}
}

func (s *reportSection) writeLines(format, sep string, w *Writer) {
	for _, l := range s.lines {
		if len(l) == 0 {
			w.Writeln(sep)
		} else {
			s.writef(w, format, l)
		}
	}
}

func (s *reportSection) AppendN(l string, v int) ReportSection {
	return s.Append(l, strconv.Itoa(v))
}

func (s *reportSection) Append(l, v string, a ...string) ReportSection {
	var line []string
	line = append(line, l, v)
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
