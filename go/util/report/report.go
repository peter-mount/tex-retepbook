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
		Set("backMatter", "blank")
}

type report struct {
	Report   Report // For templates
	Sections []Section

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

func (r *report) Section(title string) Section {
	s := &section{
		Report: r,
		Id:     "sec" + strconv.Itoa(len(r.Sections)+1),
		Title:  title,
	}
	r.Sections = append(r.Sections, s)
	return s
}
