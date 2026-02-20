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

	Html() Report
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
	html     bool
}

func (r *report) Html() Report {
	r.html = true
	return r
}

func (r *report) Write(w *Writer) {
	if r.html {
		w.Writeln(`<html><head>
<title>Report</title>
<style>
table {
	border: 1pt solid black;
	font-size: 80%;
}
tr:hover { background: #ccc; }
tr.sep td {
	border-top: 1pt solid black;
}
th {
	border-bottom: 1pt solid black;
}
td,th {
	vertical-align: top;
}
td.left { text-align:left; }
td.right {
	text-align: right;
	font-family: mono;
}

</style>
</head><body>`)
		defer func() {
			w.Writeln(`</body></html>`)
		}()
	}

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

	first := true
	_ = c.ForEach(func(s string, i int) error {
		if section == nil {
			section = r.Section(title).
				Headers(label, "Count").
				SetLeft(0)
		}

		if first {
			first = false
		} else {
			section.Separator()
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
	headers []*reportCell
	lines   []*reportRow
	widths  []int
	left    []string
	format  string // format for txt mode
	sep     string // separator for txt mode
	class   string // html class
}

type reportRow struct {
	sec       *reportSection
	idx       int
	cols      []*reportCell
	separator bool
}

type reportCell struct {
	s    string
	skip bool
}

func (s *reportSection) isLeft(i int) bool {
	return i < len(s.left) && s.left[i] != ""
}

func (s *reportSection) ensureSpace(i int, str string) {
	l := len(str)

	if s.hasHeaders() {
		// Ensure we have headers up to the requested column
		for i >= len(s.headers) {
			hi := len(s.headers)
			h := "col" + strconv.Itoa(hi+1)
			s.headers = append(s.headers, &reportCell{s: h})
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
	s.headers = nil
	for _, e := range h {
		s.headers = append(s.headers, &reportCell{s: e})
	}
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

func (s *reportSection) addRow(r *reportRow) {
	r.sec = s
	r.idx = len(s.lines)
	s.lines = append(s.lines, r)
}

func (s *reportSection) Separator() ReportSection {
	s.addRow(&reportRow{separator: true})
	return s
}

func (s *reportSection) writef(w *Writer, format string, l []*reportCell) {
	var a []any
	for _, e := range l {
		a = append(a, e.s)
	}

	w.Writef(format, a...)
	w.Writeln()
}

func (s *reportSection) write(w *Writer) {
	if len(s.lines) == 0 {
		return
	}
	if s.report.html {
		s.writeHtml(w)
	} else {
		s.writeText(w)
	}
}

func (s *reportSection) writeText(w *Writer) {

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
		l.writeText(w)
	}
	w.Writeln(sep)
}

func (s *reportSection) writeHtml(w *Writer) {
	w.Writef("<h1>%s</h1>\n", s.title)

	w.Writeln("<table cellspacing=\"0\">")
	if s.hasHeaders() {
		w.Writef("<tr>")
		for _, h := range s.headers {
			w.Writef("<th>%s</th>", h.s)
		}
		w.Writeln("</tr>")
	}

	s.class = ""
	for _, l := range s.lines {
		l.writeHtml(w)
	}

	w.Writeln("</table>")
}

func (l *reportRow) size() int {
	return len(l.cols)
}

func (l *reportRow) get(i int) string {
	return l.cols[i].s
}

func (l *reportRow) writeText(w *Writer) {
	switch {
	case l.separator:
		w.Writeln(l.sec.sep)

	default:
		l.sec.writef(w, l.sec.format, l.cols)
	}
}

func (l *reportRow) writeHtml(w *Writer) {
	switch {
	case l.separator:
		l.sec.class = "sep"
	default:
		if l.sec.class != "" {
			w.Writef("<tr class=\"%s\">", l.sec.class)
		} else {
			w.Writef("<tr>")
		}
		l.sec.class = ""

		for ci, c := range l.cols {
			if l.idx == 0 || !c.skip {
				rs := 1
				ll := len(l.sec.lines) - 1
				for i := l.idx + 1; i < ll; i++ {
					nl := l.sec.lines[i]
					if nl.separator || !nl.cols[ci].skip {
						break
					}
					rs++
				}
				cl := "right"
				if l.sec.isLeft(ci) {
					cl = "left"
				}

				if rs > 1 {
					w.Writef("<td class=\"%s\" rowspan=\"%d\">%s</td>", cl, rs, c.s)
				} else {
					w.Writef("<td class=\"%s\">%s</td>", cl, c.s)
				}
			}
		}
		w.Writeln("</tr>")
	}
}

func (s *reportSection) AppendN(l string, v int) ReportSection {
	return s.Append(l, strconv.Itoa(v))
}

func (s *reportSection) Append(l string, a ...string) ReportSection {
	var line []*reportCell
	line = append(line, &reportCell{s: l})
	for _, e := range a {
		line = append(line, &reportCell{s: e})
	}

	s.addRow(&reportRow{cols: line})

	for i, e := range line {
		s.ensureSpace(i, e.s)
	}
	return s
}

func (s *reportSection) End() Report {
	return s.report
}
