package parser

import (
	"path/filepath"
	"time"
)

type Index struct {
	destDir string
	w       *Writer
	defs    []string
	files   []string
}

func NewIndex(name string) (*Index, error) {
	w, err := NewWriter("", name)
	if err != nil {
		return nil, err
	}
	i := &Index{
		w:       w,
		destDir: filepath.Dir(name),
	}
	i.AddDef(macros...)
	return i, nil
}

func (i *Index) Close() {
	i.w.Comment("Created at %s", time.Now().Format(time.RFC1123))

	for _, l := range i.defs {
		i.w.Writeln(l)
	}

	for _, l := range i.files {
		i.w.Writef("\\input{%s}\n", l)
	}

	i.w.Close()
}

func (i *Index) AddDef(f ...string) *Index {
	i.defs = append(i.defs, f...)
	return i
}

func (i *Index) AddFile(f string) {
	i.files = append(i.files, f)
}
