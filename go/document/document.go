package document

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/distribution"
	"github.com/peter-mount/retep/go/index"
	"github.com/peter-mount/retep/go/regex"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Document being generated
type Document struct {
	DocName            string                     // Path to document being generated
	InListing          bool                       // true if we are in listing mode
	Writer             *util.Writer               // Writer to document
	Distribution       *distribution.Distribution // Distribution version we are documenting
	State              *state.State               // link to state
	listing            []string                   // Hold source code before sending to document
	wide               bool                       // Set when entered into wide mode
	inpreamble         bool                       // in the preamble
	listingStartLineNo int                        // Line number at start of listing
}

func NewDocument(task util.Task) util.Task {
	return func(ctx context.Context) error {
		index := index.GetIndex(ctx)
		state := state.GetState(ctx)

		doc := &Document{
			DocName:      filepath.Join(index.BuildDir, state.PackageName+".tex"),
			State:        state,
			Distribution: distribution.GetDistribution(ctx),
			inpreamble:   true,
		}

		fmt.Printf("Creating: %s\n", doc.DocName)

		var err error
		doc.Writer, err = util.NewWriter(doc.DocName)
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

		// First line number in distribution file for this listing once we append it
		w.listingStartLineNo = w.Distribution.LineNo + 1
	}
}

// skipListing dumps any listing content from the documentation.
// It does, however, still submits it to the Distribution as we need that code to exist.
// This is so we can exclude source from the documentation.
// see %%START and %%STOP
func (w *Document) skipListing() {
	w.InListing = false
	w.listing = nil
	// FIXME extract (** *) code into main doc from whats been deleted?
}

func (w *Document) endListing() {
	if !w.InListing {
		return
	}

	// Ensure we exit listing mode once we are done
	defer w.skipListing()

	// Now split into individual lines
	lines := util.SplitLines(w.listing)

	// Count the minimum number of leading whitespace to calculate gobble
	gobble := 0
	for i, line := range lines {
		// Expand tabs with tab stops every 4 chars
		line = util.ExpandTabs(line, 4)

		// Count the leading spaces
		c := util.CountLeadingSpace(line)
		if i == 0 {
			gobble = c
		} else {
			gobble = min(gobble, c)
		}

		// Strip out any comments
		line = util.StripComment(line)

		// Update the output
		lines[i] = line
	}

	// Remove any leading blank lines
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
		// Increment lineNo so that we show the correct starting line
		w.listingStartLineNo++
	}

	// Remove trailing blank lines
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	// Write to the documentation unless we would have listed all blanks
	if len(lines) > 0 {
		w.Writer.Writef("\\begin{reteplst}[firstnumber=%d,gobble=%d]\n", w.listingStartLineNo, gobble)
		for _, line := range lines {
			w.Writer.Writeln(line)
		}
		w.Writer.Writeln(`\end{reteplst}`)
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
	w.listingImpl(s, "")
}

func (w *Document) listingImpl(s, ref string) {
	if !w.State.ListingDisabled {
		w.startListing()
	}

	w.Distribution.AppendLine(s)

	// Strip comments
	s = util.StripComment(s)

	if ref == "" {
		w.listing = append(w.listing, s)
	} else {
		w.listing = append(w.listing, s+ref)
	}
}

// ListingRef appends a listing entry but injecting some TeX to the line
func (w *Document) ListingRef(s, ref string) {
	w.listingImpl(s, " (**"+ref+"*)")
}

func (w *Document) MacroName(a string, s int) string {
	i := util.IndexOf(a[s+1:], `\`, "{", "[", "#", " ")
	if i < 1 {
		panic(fmt.Errorf("%d:invalid macro name %d %q", w.State.LineNo, s, a))
	}
	return a[s+1 : s+i+1]
}

// DocumentLineRaw "%%%" lines are rendered as-is
func DocumentLineRaw(ctx context.Context) error {
	state := state.GetState(ctx)
	GetDocument(ctx).Writeln(state.TrimmedLine[3:])
	return nil
}

var (
	DocumentLine2 = DocumentLine(2)
	DocumentLine3 = DocumentLine(3)
)

func DocumentLine(l int) util.Task {
	return func(ctx context.Context) error {
		state := state.GetState(ctx)
		trimmed := strings.TrimSpace(state.TrimmedLine)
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
	state := state.GetState(ctx)
	matches := regex.ScanRegex(ctx, state.TrimmedLine)
	switch {
	// In listing but no matches then just write the line
	case len(matches) == 0:
		doc.Listing(state.RawLine)

	// Inject the TeX code into the listing
	default:
		doc.ListingRef(state.RawLine, strings.Join(matches, ""))
	}
	return nil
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

func DocumentSectionCmd(ctx context.Context) error {
	// This splits "%SECTION my title" into ["%%SECTION","my title"]
	state := state.GetState(ctx)
	s := strings.SplitN(state.TrimmedLine, " ", 2)

	GetDocument(ctx).Section(strings.ToLower(s[0][2:]), strings.TrimSpace(s[1]))
	return nil
}

// Section writs \clearpagefit\macro{title} to the document.
// Usually used for document sectioning commands.
//
// This will ensure the document is in wide mode.
func (w *Document) Section(macro, title string) {
	w.endPreamble()
	w.endListing()
	w.startWide()

	// needSpace number of lines remaining before we should start a new page.
	needSpace := 15
	// Reduce for these as they tend not to need the space
	if util.In(macro, "paragraph", "subparagraph", "minisec") {
		needSpace = 10
	}
	w.Writef("\\Needspace{%d\\baselineskip}\\%s{%s}\n", needSpace, macro, title)
}

func (w *Document) endPreamble() {
	if !w.inpreamble {
		return
	}

	w.inpreamble = false

	reqs := GetRequirements(w.State.PackageName)
	if len(reqs) > 0 {
		w.Writer.Writef(`
\begin{table}[ht]
\caption{Requirements for %s}
\begin{tabular*}{\textwidth}{p{3cm}l@{\extracolsep{\fill}}}
\toprule
Package & Options\\ \midrule
`, w.State.PackageName)
		for _, req := range reqs {
			pkg := req.Package
			if !req.Required {
				pkg = `\itshape{}` + pkg
			}
			if len(req.Options) == 0 {
				req.Options = []string{""}
			}
			for _, opt := range req.Options {
				w.Writer.Writef("%s & %s \\\\\n", pkg, opt)
				pkg = ""
			}
		}
		w.Writer.Writeln("\\bottomrule\n\\end{tabular*}")

		// index entries referring to a package
		for _, req := range reqs {
			w.Index("", req.Package)
		}

		w.Writer.Writeln(`\end{table}`)
	}
}

func IndexPackage(ctx context.Context) error {
	doc := GetDocument(ctx)
	state := state.GetState(ctx)

	matches := indexPackagePattern.FindAllStringSubmatch(state.RawLine, -1)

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
	indexPackagePattern = regexp.MustCompile(indexPackagePrefix + util.BraceCapturePattern)
)

func (w *Document) Index(name, title string) {
	w.index(name, title, "")
}

func (w *Document) IndexDefinition(name, title string) {
	w.index(name, title, util.IndexDefinition)
}

func (w *Document) index(name, title, reference string) {
	// Use Writef as we do NOT want a new line
	w.Writer.Writef("%s", util.IndexMacro(name, title, reference))
}

// MatchDocument adds all document based Match rules to a util
func MatchDocument(a util.Task) util.Task {
	return a.
		// %%% documents a line as is but with trailing space removed
		Match(DocumentLineRaw, util.HasPrefix, "%%%").
		// Start wide mode on first LaTeX \section
		Match(
			util.Of().
				Then(DocumentSection).
				Then(DocumentLine2), // process everthing after the %%
			util.HasPrefix,
			"%% \\section").
		// Simplify so %%section %%subsection etc can be used instead of \
		Match(
			DocumentSectionCmd,
			util.HasPrefix,
			"%%SECTION ", "%%SUBSECTION ", "%%SUBSUBSECTION ",
			"%%PARAGRAPH ", "%%SUBPARAGRAPH ",
			"%%MINISEC ").
		// Listings
		Match(ListingModeCmd, util.Equals, "%%START", "%%STOP").
		// "%% " Normal documentation text
		Match(DocumentLine2, util.HasPrefix, "%%").
		// Prefix for Makefile, bash script documentation
		Match(DocumentLine3, util.HasPrefix, "#%%").
		// Lines with list these create a blank line
		Match(DocumentNewline, util.Equals, "%%", "#%%")
}

// Minisec writes a \minisec section. Text is appended to it before a line feed. Use "" if not needed
func (w *Document) Minisec(label, text string) {
	w.Section("minisec", label)
	w.Writef("%s\n", text)
}
