package parser

import (
	"fmt"
	"io"
)

type Writer struct {
	index     *Index
	w         io.WriteCloser // Writer to file being generated
	srcFile   string         // Source file
	LineNo    int            // Current line number in source
	InListing bool           // true if we are in listing mode
}

func NewWriter(srcFile, destName string) (*Writer, error) {
	w, err := Create(destName)
	if err != nil {
		return nil, err
	}
	return &Writer{
		w:       w,
		srcFile: srcFile,
	}, nil
}

func (w *Writer) Close() {
	w.endListing()
	_ = w.w.Close()
}

func (w *Writer) Writeln(s ...any) {
	w.endListing()
	_, _ = fmt.Fprintln(w.w, s...)
}

func (w *Writer) Writef(format string, args ...any) {
	w.endListing()
	_, _ = fmt.Fprintf(w.w, format, args...)
}

func (w *Writer) Comment(format string, args ...any) {
	w.endListing()
	w.Writef("%% "+format+"\n", args...)
}

func (w *Writer) startListing() {
	if !w.InListing {
		_, _ = fmt.Fprintf(w.w, "\\begin{reteplst}[firstnumber=%d]\n", w.LineNo)
		w.InListing = true
	}
}

func (w *Writer) endListing() {
	if w.InListing {
		_, _ = fmt.Fprintln(w.w, `\end{reteplst}`)
		w.InListing = false
	}
}

func (w *Writer) Listing(s string) {
	w.startListing()
	_, _ = fmt.Fprintln(w.w, s)
}

// ListingRef appends a listing entry but injecting some TeX to the line
func (w *Writer) ListingRef(s, m string, a ...any) {
	w.Listing(s + " (**" + fmt.Sprintf(m, a...) + "*)")
}

func (w *Writer) MacroName(a string, s int) string {
	i := IndexOf(a[s+1:], `\`, "{", "[", "#", " ")
	if i < 1 {
		panic(fmt.Errorf("%d:invalid macro name %d %q", w.LineNo, s, a))
	}
	return a[s+1 : s+i+1]
}
