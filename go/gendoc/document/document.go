package document

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/gendoc/distribution"
	"github.com/peter-mount/retep/go/gendoc/requirements"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	regex2 "github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"path/filepath"
	"strings"
	"time"
)

// Document being generated
type Document struct {
	BuildDir           string                     // directory containing index and generated files
	DocName            string                     // Path to document being generated
	InListing          bool                       // true if we are in listing mode
	Writer             *util.Writer               // Writer to document
	Distribution       *distribution.Distribution // Distribution version we are documenting
	State              *state.State               // link to state
	listing            []string                   // Hold source code before sending to document
	inpreamble         bool                       // in the preamble
	listingStartLineNo int                        // Line number at start of listing
}

func NewDocument(task task.Task) task.Task {
	return func(ctx context.Context) error {
		content := GetContent(ctx)
		state := state.GetState(ctx)

		doc := &Document{
			DocName:      filepath.Join(buildDir, state.PackageName+".tex"),
			State:        state,
			Distribution: distribution.GetDistribution(ctx),
			inpreamble:   true,
		}

		if buildDir != "" {
			if util.IsVerbose() {
				fmt.Printf("Creating %s\n", doc.DocName)
			}

			var err error
			doc.Writer, err = util.NewWriter(doc.DocName)
			if err != nil {
				return err
			}
			defer doc.Close(ctx)
		}

		b := builder.TeX().
			Comment(fmt.Sprintf("Created at %s", time.Now().Format(time.RFC1123))).
			PageLayout(util.Wide).
			Chapter().Append(filepath.Base(state.FileName)).End().NL().
			//Chapter().Append(state.PackageName).End().NL().
			Label(util.LabelKey("src:package", state.PackageName)).NL().
			IndexMacro("", state.PackageName, util.IndexDefinition).NL().
			IndexMacro("packages", state.PackageName, util.IndexDefinition).
			NL()

		if reqs := requirements.Get(state.PackageName); reqs != nil {
			// As we cannot index within the TopicLongTable (it inserts a blank line somehow)
			// Add the relevant index references here pointing to the start of the table
			reqs.ForEach(func(req requirements.Requirement) error {
				b.
					IndexMacro("", req.Package, "").
					IndexMacro("packages", req.Package, "")
				if req.Required {
					b.IndexMacro("", `\RequirePackage!`+req.Package, "")
				} else {
					b.IndexMacro("", `\usepackage!`+req.Package, "")
				}
				b.NL()

				return nil
			})
		}

		doc.Write(ctx, b)

		content.AddFile(doc.DocName)

		return task.Do(doc.WithKey(ctx))
	}
}

func (w *Document) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "Document", w)
}

func GetDocument(ctx context.Context) *Document {
	if doc, ok := ctx.Value("Document").(*Document); ok {
		return doc
	}
	return nil
}

func (w *Document) startListing() {
	if !w.InListing {
		w.endPreamble()
		w.InListing = true
		w.listing = nil
		w.listing = nil

		if w.Distribution.IsActive() {
			// First line number in distribution file for this listing once we append it
			w.listingStartLineNo = w.Distribution.LineNo + 1
		} else {
			// Use source line number when no distribution
			w.listingStartLineNo = w.State.LineNo
		}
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

func (w *Document) endListing(ctx context.Context) {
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
		line = StripComment(line, ctx)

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
		w.Writer.Writeln(
			builder.TeX().
				NL().
				Begin(`reteplst`).
				Square().
				Macro(`firstnumber=`).AppendN(w.listingStartLineNo).
				Macro(`,gobble=`).AppendN(gobble).
				End(). // end [params]
				NL().
				Using(func(b builder.Builder) builder.Builder {
					for _, line := range lines {
						b.Macro(line).NL()
					}
					return b
				}).
				End(). // end reteplst
				Build())
	}

}

func (w *Document) Close(ctx context.Context) {
	if w.Writer != nil {
		w.endListing(ctx)
		w.Write(ctx, builder.TeX().
			PageLayout(util.Margin).
			NL())
		w.Writer.Close()
		w.Writer = nil
		if util.IsVerbose() {
			fmt.Printf("Closed %s\n", w.DocName)
		}
	}
}

func (w *Document) Writeln(ctx context.Context, s ...any) {
	w.endListing(ctx)
	w.Writer.Writeln(s...)
}

func (w *Document) Writef(ctx context.Context, format string, args ...any) {
	w.endListing(ctx)
	w.Writer.Writef(format, args...)
}

func (w *Document) Write(ctx context.Context, b builder.Builder) {
	// Note: do NOT think about checking w for nil here, e.g. if w==nil {return}
	// as, although it would work here, it causes pdflatex to blow up spectacularly
	// complaining that it isn't xluatex.
	//
	// Why this bizarre bug occurs is unknown.
	w.endListing(ctx)
	if w.Writer != nil {
		w.Writer.Writef("%s", b.Build())
	}
}

func (w *Document) Listing(ctx context.Context, s string) {
	w.listingImpl(ctx, s, "")
}

func (w *Document) listingImpl(ctx context.Context, s, ref string) {
	if !w.State.ListingDisabled {
		w.startListing()
	}

	w.Distribution.AppendLine(s)

	// Strip comments
	s = StripComment(s, ctx)

	if ref == "" {
		w.listing = append(w.listing, s)
	} else {
		w.listing = append(w.listing, s+ref)
	}
}

// ListingRef appends a listing entry but injecting some TeX to the line
func (w *Document) ListingRef(ctx context.Context, s, ref string) {
	w.listingImpl(ctx, s, " (**"+ref+"*)")
}

func (w *Document) MacroName(a string, s int) string {
	i := util.IndexOf(a[s+1:], `\`, "{", "[", "#", " ")
	if i < 1 {
		panic(fmt.Errorf("%d:invalid macro name %d %q", w.State.LineNo, s, a))
	}
	return a[s+1 : s+i+1]
}

// documentLineRaw "%%%" lines are rendered as-is
func documentLineRaw(ctx context.Context) error {
	state := state.GetState(ctx)
	GetDocument(ctx).Writeln(ctx, state.TrimmedLine[3:])
	return nil
}

var (
	documentLine2 = DocumentLine(2)
	documentLine3 = DocumentLine(3)

	pHash     int
	hashRegex = regex2.New().
			OneOf(&pHash,
			`\#`, `#`,
			`\{`, `{`,
			`\}`, `}`,
		).
		MustCompile()
)

func DocumentLine(l int) task.Task {
	return func(ctx context.Context) error {
		state := state.GetState(ctx)
		trimmed := strings.TrimSpace(state.TrimmedLine)

		// Look for any #
		for _, match := range hashRegex.FindAllStringSubmatch(trimmed, -1) {
			if util.In(match[pHash], `#`, `{`, `}`) {
				return state.Errorf("Unescaped %s present\n%s", match[pHash], trimmed)
			}
		}

		GetDocument(ctx).Writeln(ctx, trimmed[l:])
		return nil
	}
}

func documentNewline(ctx context.Context) error {
	GetDocument(ctx).Writeln(ctx)
	return nil
}

// DocumentSourceLine inserts source code into the document
func DocumentSourceLine(ctx context.Context) error {
	doc := GetDocument(ctx)
	state := state.GetState(ctx)
	doc.Listing(ctx, state.RawLine)
	return nil
}

// documentSection handles "%% \section".
// This simply ensures we start wide mode on the first section
func documentSection(ctx context.Context) error {
	// Put document into wide mode
	doc := GetDocument(ctx)
	doc.endPreamble()
	doc.endListing(ctx)
	return nil
}

func (w *Document) FirstSection(ctx context.Context) {
	w.endPreamble()
	w.endListing(ctx)
}

func (w *Document) endPreamble() {
	if !w.inpreamble {
		return
	}

	w.inpreamble = false

	//requirements.Table(w.Writer, w.State.PackageName)
}
