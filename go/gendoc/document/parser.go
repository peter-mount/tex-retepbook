package document

import (
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
)

// MatchDocument adds all document based Match rules to a util
func MatchDocument(a task.Task) task.Task {
	return a.
		// %%% documents a line as is but with trailing space removed
		Match(documentLineRaw, util.HasPrefix, "%%%").
		// Start wide mode on first LaTeX \section
		Then(documentSectionCmd).
		// Listings
		Match(listingModeCmd, util.Equals, "%%START", "%%STOP").
		// "%% " Normal documentation text
		Match(documentLine2, util.HasPrefix, "%%").
		// Prefix for Makefile, bash script documentation
		Match(documentLine3, util.HasPrefix, "#%%").
		// Lines with list these create a blank line
		Match(documentNewline, util.Equals, "%%", "#%%")
}
