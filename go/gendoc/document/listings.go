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
		//Append(`.*`).
		WhiteSpace().
		EndOfLine().
		MustCompile()
)

func StripComment(s string, ctx context.Context) string {
	// Now if it's just whitespace or a comment then blank it.
	if tl := strings.TrimSpace(s); tl == "" || tl[0] == '%' {
		s = ""
	} else if match := stripCommentRegex.FindStringSubmatch(s); match != nil {
		s = match[pStripCommentContent]
		embed, label := match[pStripCommentEmbed], match[pStripCommentLabel]
		if label != "" {
			if prefix := state2.GetState(ctx).Get(util.MacroLabelKey); prefix != "" {
				label = prefix + ":" + label
			}
			embed = `(**\label{` + label + `}*)`
		}
		if embed != "" {
			s = s + embed
		}
	}

	return s
}
