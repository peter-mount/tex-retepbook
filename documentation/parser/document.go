package parser

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Document being generated
type Document struct {
	DocName      string        // Path to document being generated
	InListing    bool          // true if we are in listing mode
	Writer       *Writer       // Writer to document
	Distribution *Distribution // Distribution version we are documenting
	State        *State        // link to state
	listing      []string      // Hold source code before sending to document
	wide         bool          // Set when entered into wide mode
	inpreamble   bool          // in the preamble
}

func NewDocument(task Task) Task {
	return func(ctx context.Context) error {
		index := GetIndex(ctx)
		state := GetState(ctx)

		doc := &Document{
			DocName:      filepath.Join(index.BuildDir, state.PackageName+".tex"),
			State:        state,
			Distribution: GetDistribution(ctx),
			inpreamble:   true,
		}

		fmt.Printf("Creating: %s\n", doc.DocName)

		var err error
		doc.Writer, err = NewWriter(doc.DocName)
		if err != nil {
			return err
		}
		defer doc.Close()

		doc.Writer.Comment("Created at %s", time.Now().Format(time.RFC1123))
		doc.Writer.Writef("\\chapter{%s}", state.PackageName)

		index.AddFile(doc.DocName)

		return task.Do(doc.WithKey(ctx))
	}
}

func (w *Document) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "Document", w)
}

func GetDocument(ctx context.Context) *Document {
	return ctx.Value("Document").(*Document)
}

func (w *Document) startWide() {
	if !w.wide {
		w.endPreamble()
		w.wide = true
		w.Writer.Writef(`\pagelayout{wide}`)
	}
}

func (w *Document) startListing() {
	if !w.InListing {
		w.endPreamble()
		w.InListing = true
		w.listing = nil
	}
}

func (w *Document) endListing() {
	if w.InListing {
		// First line number in distribution file for this listing once we
		// append it
		lineNo := w.Distribution.LineNo + 1

		// Append the listing
		w.Distribution.Append(w.listing)

		// Now split into individual lines
		lines := SplitLines(w.listing)

		// Count the minimum number of leading whitespace to calculate gobble
		gobble := 0
		for i, line := range lines {
			// Expand tabs with tab stops every 4 chars
			line = ExpandTabs(line, 4)
			lines[i] = line

			// Count the leading spaces
			c := CountLeadingSpace(line)
			if i == 0 {
				gobble = c
			} else {
				gobble = min(gobble, c)
			}
		}

		// Write to the documentation
		w.Writer.Writef("\\begin{reteplst}[firstnumber=%d,gobble=%d]\n", lineNo, gobble)
		for _, line := range lines {
			w.Writer.Writeln(line)
		}
		w.Writer.Writeln(`\end{reteplst}`)

		w.InListing = false
		w.listing = nil
	}
}

func (w *Document) Close() {
	if w.Writer != nil {
		w.endListing()

		if w.wide {
			w.Writer.Writef(`\pagelayout{margin}`)
			w.wide = false
		}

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
	w.listing = append(w.listing, s)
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

const (
	DocumentLineRawPrefix = "%%%"
)

// DocumentLineRaw "%%%" lines are rendered as-is
func DocumentLineRaw(ctx context.Context) error {
	GetDocument(ctx).Writeln(GetTrimmedLine(ctx)[3:])
	return nil
}

var (
	DocumentLine2 = DocumentLine(2)
	DocumentLine3 = DocumentLine(3)
)

func DocumentLine(l int) Task {
	return func(ctx context.Context) error {
		trimmed := strings.TrimSpace(GetTrimmedLine(ctx))
		GetDocument(ctx).Writeln(trimmed[l:])
		return nil
	}
}

func DocumentNewline(ctx context.Context) error {
	GetDocument(ctx).Writeln()
	return nil
}

// DocumentSourceLine inserts source code into the document
func DocumentSourceLine(ctx context.Context) error {
	doc := GetDocument(ctx)
	line := GetLine(ctx)
	matches := ScanRegex(GetTrimmedLine(ctx))
	if len(matches) == 0 {
		doc.Listing(line)
	} else {
		doc.ListingRef(line, strings.Join(matches, ""))
	}
	return StopTask
}

// DocumentSection handles "%% \section".
// This simply ensures we start wide mode on the first section
func DocumentSection(ctx context.Context) error {
	// Put document into wide mode
	doc := GetDocument(ctx)
	doc.endPreamble()
	doc.endListing()
	doc.startWide()
	return nil
}

func (w *Document) endPreamble() {
	if !w.inpreamble {
		return
	}

	w.inpreamble = false

	reqs := GetRequirements(w.State.PackageName)
	if len(reqs) > 0 {
		//w.Writer.Writeln(`\section{Requirements}`)
		w.Writer.Writef("\\begin{table*}[h!]\\caption{Requirements for %s}\n", w.State.PackageName)
		w.Writer.Writeln(`\begin{tabular}{p{3cm} p{8cm}}\toprule Package & Options \\ \midrule`)
		for _, req := range reqs {
			if req.Required {
				w.Writer.Writef(`\programCommand{`)
			} else {
				w.Writer.Writef(`\programStatement{\itshape `)
			}
			w.Writer.Writef("%s} & %s \\\\\n", req.Package, req.Options)
		}
		w.Writer.Writeln(`\bottomrule\end{tabular}`)

		// index entries referring to a package
		for _, req := range reqs {
			w.Index("", req.Package)
		}

		w.Writer.Writeln(`\end{table*}`)
	}
}

func IndexPackage(ctx context.Context) error {
	doc := GetDocument(ctx)
	line := GetLine(ctx)

	matches := indexPackagePattern.FindAllStringSubmatch(line, -1)

	for _, m := range matches {
		if len(m) > 2 {
			doc.IndexDefinition("", m[2])
		}
	}

	return nil
}

var (
	providesPackageText = "ProvidesPackage"
	providesClass       = "ProvidesClass"
	indexPackagePrefix  = `\\(` + providesPackageText + "|" + providesClass + `)`
	indexPackagePattern = regexp.MustCompile(indexPackagePrefix + BracePattern)
)

func (w *Document) Index(name, title string) {
	w.index(name, title, "")
}

func (w *Document) IndexDefinition(name, title string) {
	w.index(name, title, IndexDefinition)
}

func (w *Document) index(name, title, reference string) {
	// Use Writef as we do NOT want a new line
	w.Writer.Writef("%s", IndexMacro(name, title, reference))
}

func IndexMacro(name, title, reference string) string {
	// Encode title so that it's makeindex friendly
	s := strings.Split(title, "!")
	for i, a := range s {
		if strings.ContainsAny(a, "@\\") {
			// Strip out \ and @ from sort key
			b := strings.ReplaceAll(a, `\`, ``)
			b = strings.ReplaceAll(b, `@`, ``)
			// In the text replace \ with  \textbackslash
			a = strings.ReplaceAll(a, `\`, `\textbackslash{}`)
			// Now form the new entry
			s[i] = b + "@" + a
		}
	}
	title = strings.Join(s, "!")

	s = []string{`\index`}
	if name != "" {
		s = append(s, "[", name, "]")
	}
	s = append(s, "{", title)
	if reference != "" {
		s = append(s, "|", reference)
	}
	return strings.Join(append(s, "}"), "")
}

// MatchDocument adds all document based Match rules to a task
func MatchDocument(a Task) Task {
	return a.
		// %%% documents a line as is but with trailing space removed
		Match(DocumentLineRaw, HasPrefix, "%%%").
		// Start wide mode on first section
		Match(Of(DocumentSection, DocumentLine2), HasPrefix, "%% \\section").
		// "%% " Normal documentation text
		Match(DocumentLine2, HasPrefix, "%%").
		// Prefix for Makefile, bash script documentation
		Match(DocumentLine3, HasPrefix, "#%%").
		// Lines with list these create a blank line
		Match(DocumentNewline, Equals, "%%", "#%%")
}
