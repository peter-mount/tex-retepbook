package macros

import (
	"context"
	"github.com/peter-mount/retep/go/gendoc/document"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
)

const (
	listingKey = "listingKey"
	listingEnv = `reteplstplain`
)

var (
	listingRegex = regex.New().
		//
		StartOfLine().WhiteSpace().OneOf(nil, `%%%`, `%%`).WhiteSpace().
		Append(`LISTING`).
		MustCompile()

	listingEndRegex = regex.New().
		//
		StartOfLine().WhiteSpace().OneOf(nil, `%%%`, `%%`).WhiteSpace().
		Append(`END`).
		MustCompile()

	pListingLine     int
	listingLineRegex = regex.New().
		//
		StartOfLine().WhiteSpace().OneOf(nil, `%%%`, `%%`).
		Group(&pListingLine).Append(`.+`).End().
		EndOfLine().
		MustCompile()
)

func MacroListing(ctx context.Context) error {
	state := state.GetState(ctx)

	if listing, ok := state.GetData(listingKey).(*Listing); ok {
		line := state.TrimmedLine

		if listingEndRegex.MatchString(line) {
			listing.End(ctx)
			state.Remove(listingKey)
			return state.Consume(ctx)
		}

		if match := listingLineRegex.FindStringSubmatch(line); match != nil {
			listing.Add(match[pListingLine])
			return state.Consume(ctx)
		}

		return state.Error("Invalid listing line")
	}

	if listingRegex.MatchString(state.TrimmedLine) {
		state.SetData(listingKey, &Listing{})
		return state.Consume(ctx)
	}

	return nil
}

type Listing struct {
	lines []string
}

func (l *Listing) Add(line string) {
	l.lines = append(l.lines, line)
}

func (l *Listing) End(ctx context.Context) {
	b := builder.TeX().
		Begin(listingEnv).NL()

	for _, line := range l.lines {
		b.Macro(line).NL()
	}

	b.End()

	document.GetDocument(ctx).Write(ctx, b)
}
