package report

import (
	"bytes"
	"github.com/peter-mount/retep/go/util"
)

type Report interface {
	Section(title string) ReportSection

	CounterSection(title, label string, c util.Counter, counterType CounterType) Report

	AlternateSection(title string, f func(ReportSection)) Report

	Write(w *util.Writer)
	WriteToFile(string) error
	String() string
}

func NewReport() Report {
	return &report{}
}

type report struct {
	sections []ReportSection
}

func (r *report) Write(w *util.Writer) {
	w.Writeln()

	for _, sec := range r.sections {
		sec.write(w)
	}

	w.Writeln(`</body></html>`)
}

func (r *report) WriteToFile(fileName string) error {
	w, err := util.NewWriter(fileName)
	if err != nil {
		return err
	}
	defer w.Close()

	r.Write(w)

	return w.Error()
}

func (r *report) String() string {
	var buf bytes.Buffer
	r.Write(util.NewIoWriter(&buf))
	return buf.String()
}

type CounterType uint8

const (
	CounterNone  CounterType = iota
	CounterTotal CounterType = 1 << (iota - 1)
	CounterCount
)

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
