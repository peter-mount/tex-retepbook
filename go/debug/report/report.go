package report

import (
	"context"
	"github.com/peter-mount/retep/go/util/report"
	"io"
)

type Report interface {
	Put(string, any) Report
	Get(string) any
	execute(w io.Writer) error
	withKey(ctx context.Context) context.Context
}

func (r *reporter) withKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "Report", r)
}

func GetReport(ctx context.Context) Report {
	return ctx.Value("Report").(Report)
}

// cannot call this report as that causes package imports to break
type reporter struct {
	properties map[string]any
}

func newReport() Report {
	return &reporter{
		properties: make(map[string]any),
	}
}

func (r *reporter) Put(k string, v any) Report {
	r.properties[k] = v
	return r
}

func (r *reporter) Get(k string) any {
	return r.properties[k]
}

func (r *reporter) execute(w io.Writer) error {
	return report.ExecuteTemplate(w, r.properties)
}
