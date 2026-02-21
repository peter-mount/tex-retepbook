package report

import (
	"github.com/peter-mount/retep/go/util"
	"io"
	"os"
	"strconv"
)

type Report interface {
	Set(k string, v any) Report
	Get(k string) any

	Group(title string) Report
	Section(title string) Section

	CounterSection(title, label string, c util.Counter, counterType CounterType) Report

	AlternateSection(title string, f func(Section)) Report

	Write(io.Writer) error
	WriteToFile(string) error
}

func NewReport() Report {
	r := &report{}
	r.Report = r // link back to itself for reports
	return r.
		Set("title", "Report").
		Set("frontMatter", "blank").
		Set("backMatter", "blank").
		Set("nav", "blank")
}

type report struct {
	Report   Report // For templates
	Sections []any

	Data util.StringMap[any]
}

func (r *report) Set(k string, v any) Report {
	r.Data.Put(k, v)
	return r
}

func (r *report) Get(k string) any {
	return r.Data.Get(k)
}

func (r *report) Write(w io.Writer) error {
	return rootTemplate.ExecuteTemplate(w, "report", r)
}

func (r *report) WriteToFile(fileName string) error {
	w, err := os.Create(fileName)
	if err != nil {
		return err
	}
	defer w.Close()

	return r.Write(w)
}

func (r *report) AlternateSection(title string, f func(Section)) Report {
	if f != nil {
		s := r.Section(title)
		defer s.End()
		f(s)
	}
	return r
}

type child struct {
	Report *report
	Id     string
	Title  string
}

func (r *report) addChild(s any) {
	id := "sec" + strconv.Itoa(len(r.Sections)+1)
	if c, ok := s.(*group); ok {
		c.Id = id
	} else if c, ok := s.(*section); ok {
		c.Id = id
	}

	r.Sections = append(r.Sections, s)
}
