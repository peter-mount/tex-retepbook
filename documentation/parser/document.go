package parser

import (
	"context"
	"fmt"
)

// Document being generated
type Document struct {
	DocName   string  // Path to document being generated
	InListing bool    // true if we are in listing mode
	Writer    *Writer // Writer to document
	State     *State  // link to state
}

func NewDocument(task Task) Task {
	return func(ctx context.Context) error {
		state := GetState(ctx)

		doc := &Document{
			DocName: state.PackageName + ".tex",
			State:   state,
		}

		return task.Do(doc.WithKey(ctx))
	}
}

func (w *Document) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "Document", w)
}

func GetDocument(ctx context.Context) *Document {
	return ctx.Value("Document").(*Document)
}

func (w *Document) CreateDocument(ctx context.Context) (context.Context, error) {
	if w.Writer == nil {
		fmt.Printf("Creating: %s\n", w.DocName)

		var err error
		w.Writer, err = NewWriter(w.DocName)
		if err != nil {
			return ctx, err
		}
		defer w.Close()
	}

	// Pass to task with document included
	return w.WithKey(ctx), nil
}

func (w *Document) startListing() {
	if !w.InListing {
		w.Writer.Writef("\\begin{reteplst}[firstnumber=%dgobble=0]\n", w.State.LineNo)
		w.InListing = true
	}
}

func (w *Document) endListing() {
	if w.InListing {
		w.Writer.Writef(`\end{reteplst}`)
		w.InListing = false
	}
}

func (w *Document) Close() {
	if w.Writer != nil {
		w.endListing()
		w.Writer.Close()
		w.Writer = nil
	}
}

func (w *Document) Writeln(s ...any) {
	w.endListing()
	w.Writer.Writeln(s...)
}

func (w *Document) Writef(format string, args ...any) {
	w.endListing()
	w.Writer.Writef(format, args...)
}

func (w *Document) Comment(format string, args ...any) {
	w.endListing()
	w.Writef("%% "+format+"\n", args...)
}

func (w *Document) Listing(s string) {
	w.startListing()
	w.Writer.Writeln(s)
}

// ListingRef appends a listing entry but injecting some TeX to the line
func (w *Document) ListingRef(s, m string, a ...any) {
	w.Listing(s + " (**" + fmt.Sprintf(m, a...) + "*)")
}

func (w *Document) MacroName(a string, s int) string {
	i := IndexOf(a[s+1:], `\`, "{", "[", "#", " ")
	if i < 1 {
		panic(fmt.Errorf("%d:invalid macro name %d %q", w.State.LineNo, s, a))
	}
	return a[s+1 : s+i+1]
}
