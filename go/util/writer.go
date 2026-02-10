package util

import (
	"fmt"
	"io"
)

type Writer struct {
	w io.WriteCloser // Writer to file being generated
}

func NewWriter(destName string) (*Writer, error) {
	w, err := Create(destName)
	if err != nil {
		return nil, err
	}
	return &Writer{w: w}, nil
}

func (w *Writer) Close() {
	if w != nil {
		_ = w.w.Close()
	}
}

func (w *Writer) Writeln(s ...any) {
	_, _ = fmt.Fprintln(w.w, s...)
}

func (w *Writer) Writef(format string, args ...any) {
	_, _ = fmt.Fprintf(w.w, format, args...)
}

func (w *Writer) Comment(format string, args ...any) {
	w.Writef("%% "+format+"\n", args...)
}
