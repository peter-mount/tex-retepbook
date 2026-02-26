package document

import (
	"context"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"strings"
)

func listingModeCmd(ctx context.Context) error {
	state := state2.GetState(ctx)
	wasDisabled := state.ListingDisabled
	nowDisabled := strings.HasPrefix(state.TrimmedLine, "%%STOP")

	switch {
	// Going from enabled to disabled then we need to write the listing so far
	case !wasDisabled && nowDisabled:
		GetDocument(ctx).endListing(ctx)
	// Going from disabled to enabled then we need to skip the existing lines
	case wasDisabled && !nowDisabled:
		GetDocument(ctx).skipListing()
	}

	// Now set the new state
	state.ListingDisabled = nowDisabled

	return nil
}

var (
	pStripCommentContent int
	pStripCommentEmbed   int
	pStripCommentLabel   int
	stripCommentRegex    = regex.New().
		//
		StartOfLine().
		Group(&pStripCommentContent).Append(`.*`).End().
		WhiteSpace().
		//
		Append(`%`).
		OptionalGroup(nil).Append(`%LABEL `).
		Group(&pStripCommentLabel).Append(`[a-zA-Z0-9@:]+`).End().
		End().
		//
		WhiteSpace().
		OptionalGroup(&pStripCommentEmbed).
		Append(`\(\*\*`).
		Append(`.+`).
		Append(`\*\)`).
		End().
		WhiteSpace().
		EndOfLine().
		MustCompile()

	pStripCommentContent2 int
	stripCommentRegex2    = regex.New().
		//
		StartOfLine().
		Group(&pStripCommentContent2).Append(`.+`).End().
		Append(`%`).
		OptionalGroup(nil).Append(`.*`).End().
		EndOfLine().
		MustCompile()
)

func stripComment(s string) (string, string, string) {
	// Now if it's just whitespace or a comment then blank it.
	if tl := strings.TrimSpace(s); tl == "" || tl[0] == '%' {
		return "", "", ""
	}

	// Handle %%LABEL or % (** macro *)
	if match := stripCommentRegex.FindStringSubmatch(s); match != nil {
		return match[pStripCommentContent], match[pStripCommentLabel], match[pStripCommentEmbed]
	}

	// Strip any remaining comments
	if match := stripCommentRegex2.FindStringSubmatch(s); match != nil {
		return match[pStripCommentContent2], "", ""
	}

	// No match so use as-is
	return s, "", ""
}

func StripComment(s string, ctx context.Context) string {
	content, label, embed := stripComment(s)

	if label != "" {
		if prefix := state2.GetState(ctx).Get(util.MacroLabelKey); prefix != "" {
			label = prefix + ":" + label
		}
		content = content + `(**\label{` + label + `}*)`
	}

	if embed != "" {
		content = content + embed
	}

	return content
}
