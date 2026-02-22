package report

import (
	"github.com/peter-mount/retep/go/util/report"
	"io"
)

const (
	logFileSize  = "Log size"
	filesWritten = "Files written"
)

type Report interface {
	Put(string, any) Report
	Execute(w io.Writer) error
}

// cannot call this report as that causes package imports to break
type reporter struct {
	properties map[string]any
}

func NewReport() Report {
	return &reporter{
		properties: make(map[string]any),
	}
}

func (r *reporter) Put(k string, v any) Report {
	r.properties[k] = v
	return r
}

func (r *reporter) Execute(w io.Writer) error {
	return report.ExecuteTemplate(w, r.properties)
}
