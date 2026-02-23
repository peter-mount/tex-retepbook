package document

import (
	"context"
	state2 "github.com/peter-mount/retep/go/state"
	"strings"
)

func listingModeCmd(ctx context.Context) error {
	state := state2.GetState(ctx)
	wasDisabled := state.ListingDisabled
	nowDisabled := strings.HasPrefix(state.TrimmedLine, "%%STOP")

	switch {
	// Going from enabled to disabled then we need to write the listing so far
	case !wasDisabled && nowDisabled:
		GetDocument(ctx).endListing()
	// Going from disabled to enabled then we need to skip the existing lines
	case wasDisabled && !nowDisabled:
		GetDocument(ctx).skipListing()
	}

	// Now set the new state
	state.ListingDisabled = nowDisabled

	return nil
}
