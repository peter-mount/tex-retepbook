package util

import (
	"fmt"
	"io"
)

type Writer struct {
	w   io.Writer // Writer to file being generated
	err error     // Pending error
}

func NewWriter(destName string) (*Writer, error) {
	w, err := Create(destName)
	if err != nil {
		return nil, err
	}
	return &Writer{w: w}, nil
}

func NewIoWriter(w io.Writer) *Writer {
	return &Writer{w: w}
}

func (w *Writer) Error() error {
	return w.err
}

func (w *Writer) Close() {
	if w != nil {
		if wc, ok := w.w.(io.WriteCloser); ok {
			_ = wc.Close()
		}
	}
}

func (w *Writer) Writeln(s ...any) {
	if w.err == nil {
		_, w.err = fmt.Fprintln(w.w, s...)
	}
}

func (w *Writer) Writef(format string, args ...any) {
	if w.err == nil {
		_, w.err = fmt.Fprintf(w.w, format, args...)
	}
}

func (w *Writer) Comment(format string, args ...any) {
	w.Writef("%% "+format+"\n", args...)
}
