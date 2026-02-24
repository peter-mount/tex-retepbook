package report

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"io"
	"strings"
)

type Report interface {
	Put(string, any) Report
	Get(string) any
	Group(string) Group

	AddDataSet(k string) dataset.Builder[Report]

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
	stats      util.List[*dataset.DataSet[*dataset.Counter]]
	groups     util.StringMap[Group]
	styles     util.SequentialMap[string, []string]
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

func (r *reporter) AddDataSet(k string) dataset.Builder[Report] {
	return dataset.New[Report](&reportHandler{
		r: r,
		k: k,
	})
}

type reportHandler struct {
	r *reporter
	k string
}

func (r *reportHandler) PutDataSet(v any) Report {
	return r.r.Put(r.k, v)
}

func (r *reportHandler) SetStyle(k string, v string) {
	fmt.Printf("RHD SetStyle %q\n%v\n", k, v)
	r.r.SetStyle(k, v)
}

func (r *reporter) SetStyle(k string, v string) Report {
	if len(v) > 0 {
		r.styles.Replace(k, func(k string, i []string) []string {
			return append(i, v)
		})
	}
	return r
}

func (r *reporter) Get(k string) any {
	return r.properties[k]
}

func (r *reporter) Group(n string) Group {
	return r.groups.PutIfAbsent(n, r.newGroup)
}

func (r *reporter) statistics() []*dataset.DataSet[*dataset.Counter] {
	fmt.Println("statistics", r.stats.Size())
	r.stats.Sort(func(a *dataset.DataSet[*dataset.Counter], b *dataset.DataSet[*dataset.Counter]) bool {
		return strings.ToLower(a.Title) < strings.ToLower(b.Title)
	})

	s := r.stats.Slice()
	fmt.Println(r.stats.Size(), len(s))
	return s
}

func (r *reporter) execute(w io.Writer) error {
	// Insert each groups data in the predefined order
	_ = r.groups.ForEach(func(k string, g Group) error {
		r.Put(k, g.entries())
		return nil
	})

	r.Put("styles", r.styles.Values())

	return rootTemplate.ExecuteTemplate(w,
		"report",
		r.properties)
}
