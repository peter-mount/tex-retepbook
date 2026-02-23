package report

import (
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"reflect"
	"strings"
)

type Group interface {
	Add(any) Group
	End() Report

	SortWith(Sorter) Group
	entries() []any
}

type group struct {
	r      *reporter
	name   string
	sorter Sorter
	m      util.StringMap[any]
}

type Sorter func(string, string) bool

func (r *reporter) newGroup(name string) Group {
	return &group{r: r, name: name}
}

func (g *group) Add(v any) Group {
	k := getTitle(v)

	if g.m.ContainsKey(k) {
		panic(fmt.Errorf("group %s already has %q defined", g.name, k))
	}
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
		r = append(r, g.m.Get(k))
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

type titledStruct interface {
	Title() string
}

func getTitle(a any) string {
	// Look for Title() method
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
