package nomencl

import (
	"context"
	"github.com/peter-mount/retep/go/util/dataset"
	"strings"
)

type NomenclEntry struct {
	Group string // Group
	Sort  string // Sort key
	Key   string // Key shown in document
	Desc  string // Description
}

const (
	prefix  = `\nomenclatureentry{`
	sortEnd = `@[{`
	keyEnd  = `}]\begingroup `
	descEnd = `\nomeqref`
)

func createToc(src string) *NomenclEntry {
	_, s, ok := match(src, prefix)
	if !ok {
		return nil
	}

	f := &NomenclEntry{}

	f.Sort, s, ok = match(s, sortEnd)
	if !ok {
		return nil
	}

	f.Key, s, ok = match(s, keyEnd)
	if !ok {
		return nil
	}

	// For some reason the Sort key includes Key as well so strip it
	if strings.HasSuffix(f.Sort, f.Key) && len(f.Sort) > len(f.Key) {
		f.Sort = strings.TrimSuffix(f.Sort, f.Key)
	}

	f.Desc, s, ok = match(s, descEnd)
	if !ok {
		return nil
	}

	if f.Sort == "" {
		f.Sort = f.Key
	}

	switch g := f.Sort[0]; {
	case g >= 'a' && g <= 'z',
		g >= 'A' && g <= 'Z':
		f.Group = strings.ToUpper(string(f.Sort[0]))
	case g >= '0' && g <= '9':
		f.Group = "1"
	default:
		f.Group = "#"
	}

	return f
}

func match(s, p string) (string, string, bool) {
	i := strings.Index(s, p)
	if i < 0 {
		return "", "", false
	}
	return s[:i], s[i+len(p):], true
}

func newToc(ctx context.Context) error {
	aux := GetNomencl(ctx)

	if toc := createToc(aux.line); toc != nil {
		aux.nomencl.Put(toc.Sort, toc)
	}

	return nil
}

func (a *Nomencl) generateNomencl(p dataset.DataRowConsumer) {
	_ = a.nomencl.ForEachSortedKey(func(_ string, v *NomenclEntry) error {
		p(v.Group, v.Sort, v.Key, v.Desc)
		return nil
	})
}
