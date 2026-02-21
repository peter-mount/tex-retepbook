package report

import (
	"github.com/peter-mount/retep/go/util"
	"strconv"
)

type ReportSection interface {
	Headers(h ...string) ReportSection
	SetLeft(i int) ReportSection

	Separator() ReportSection

	Append(l string, a ...string) ReportSection
	AppendN(l string, v int) ReportSection

	End() Report
	write(w *util.Writer)
}

type reportSection struct {
	report  *report
	title   string
	headers []string
	lines   []*reportRow
	left    []string
	class   string // html class
}

func (s *reportSection) isLeft(i int) bool {
	return i < len(s.left) && s.left[i] != ""
}

func (s *reportSection) ensureSpace(i int) {

	if s.hasHeaders() {
		// Ensure we have headers up to the requested column
		for i >= len(s.headers) {
			hi := len(s.headers)
			h := "col" + strconv.Itoa(hi+1)
			s.headers = append(s.headers, h)
		}
	}

	for i >= len(s.left) {
		s.left = append(s.left, "")
	}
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
	s.ensureSpace(len(h))
	return s
}

func (s *reportSection) hasHeaders() bool {
	return len(s.headers) > 0
}

func (s *reportSection) addRow(r *reportRow) {
	r.sec = s
	r.idx = len(s.lines)
	s.lines = append(s.lines, r)
}

func (s *reportSection) Separator() ReportSection {
	s.addRow(&reportRow{separator: true})
	return s
}

func (s *reportSection) write(w *util.Writer) {
	if len(s.lines) == 0 {
		return
	}

	w.Writef("<a name=\"%s\"></a>\n", s.title)
	w.Writef("<h1>%s</h1>\n", s.title)

	w.Writeln("<table cellspacing=\"0\">")

	if s.hasHeaders() {
		w.Writef("<tr>")
		for _, h := range s.headers {
			w.Writef("<th>%s</th>", h)
		}
		w.Writeln("</tr>")
	}

	s.class = ""
	for _, l := range s.lines {
		l.write(w)
	}

	w.Writeln("</table>")
}

func (s *reportSection) AppendN(l string, v int) ReportSection {
	return s.Append(l, strconv.Itoa(v))
}

func (s *reportSection) Append(l string, a ...string) ReportSection {
	var line []string
	line = append(line, l)
	line = append(line, a...)

	s.addRow(&reportRow{cols: line})

	s.ensureSpace(len(line))

	return s
}

func (s *reportSection) End() Report {
	return s.report
}
