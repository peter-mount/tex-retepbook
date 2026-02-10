package parser

import (
	"context"
	"fmt"
	"io"
)

type Writer struct {
	index *Index
	w     io.WriteCloser // Writer to file being generated
}

func NewWriter(destName string) (*Writer, error) {
	w, err := Create(destName)
	if err != nil {
		return nil, err
	}
	return &Writer{w: w}, nil
}

func (w *Writer) WithKey(key string, ctx context.Context) context.Context {
	return context.WithValue(ctx, "WriterKey", key)
}

func GetWriter(key string, ctx context.Context) *Writer {
	return ctx.Value(key).(*Writer)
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
