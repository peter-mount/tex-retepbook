package report

import (
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"reflect"
	"strings"
)

type Group interface {
	Add(any) Group
	End() Report

	AddDataSet() dataset.Builder[Group]

	SortWith(Sorter) Group
	entries() []any
}

type group struct {
	r      *reporter
	name   string
	sorter Sorter
	m      util.StringMap[any]
}

type groupHandler struct {
	g *group
}

func (r *groupHandler) PutDataSet(v any) Group {
	return r.g.Add(v)
}

func (r *groupHandler) SetStyle(k string, v string) {
	r.g.r.SetStyle(k, v)
}

func (g *group) AddDataSet() dataset.Builder[Group] {
	return dataset.New[Group](&groupHandler{g: g})
}

type Sorter func(string, string) bool

func (r *reporter) newGroup(name string) Group {
	return &group{r: r, name: name}
}

func (g *group) Add(v any) Group {
	k := getTitle(v)
	g.m.Put(k, v)
	return g
}

func (g *group) End() Report {
	return g.r
}

func (g *group) SortWith(s Sorter) Group {
	if g.sorter != nil {
		panic("Sorter already set")
	}
	g.sorter = s
	return g
}

func (g *group) entries() []any {
	if g.sorter == nil {
		g.sorter = CaseInsensitiveSort
	}
	var r []any
	for _, k := range g.m.SortedKeys(g.sorter) {
		v := g.m.Get(k)

		// If title has spaces or ~ at the start then remove them.
		// ~ used to force an entry at the end, space at the beginning.
		origTitle := getTitle(v)
		title := strings.TrimSpace(origTitle)
		if util.HasPrefix(title, "~") {
			title = title[1:]
		}
		if title != origTitle {
			setTitle(v, title)
		}

		r = append(r, v)
	}
	return r
}

// CaseInsensitiveSort default for group, sort case insensitively
func CaseInsensitiveSort(a, b string) bool {
	return strings.ToLower(a) < strings.ToLower(b)
}

// PrefixedSorter will ensure p is always first, then case insensitively
func PrefixedSorter(p string) Sorter {
	return func(a string, b string) bool {
		return a == p || (b != p && CaseInsensitiveSort(a, b))
	}
}

func getTitle(a any) string {
	// Look for Title() method
	type titledStruct interface {
		Title() string
	}
	if t, ok := a.(titledStruct); ok {
		return t.Title()
	}

	// None so look for a Field in a struct
	v := reflect.ValueOf(a)
	k := v.Kind()

	if k == reflect.Pointer {
		v = v.Elem()
		k = v.Kind()
	}

	if k == reflect.Struct {
		f := v.FieldByName("Title")
		if f.IsValid() && !f.IsZero() {
			return f.String()
		}
	}

	panic(fmt.Errorf("type %T has no method Title() or field Title", a))
}

func setTitle(a any, s string) {
	// Look for Title() method
	type titledStruct interface {
		SetTitle(string)
	}
	if t, ok := a.(titledStruct); ok {
		t.SetTitle(s)
		return
	}

	// None so look for a Field in a struct
	v := reflect.ValueOf(a)
	k := v.Kind()

	if k == reflect.Pointer {
		v = v.Elem()
		k = v.Kind()
	}

	if k == reflect.Struct {
		f := v.FieldByName("Title")
		if f.IsValid() && !f.IsZero() {
			f.Set(reflect.ValueOf(s))
			return
		}
	}

	panic(fmt.Errorf("type %T has no method SetTitle() or field Title", a))
}
