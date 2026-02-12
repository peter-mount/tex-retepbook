package document

import (
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"strings"
)

// MatchDocument adds all document based Match rules to a util
func MatchDocument(a task.Task) task.Task {
	return a.
		// %%% documents a line as is but with trailing space removed
		Match(documentLineRaw, util.HasPrefix, "%%%").
		// Start wide mode on first LaTeX \section
		Match(
			task.Of().
				Then(documentSection).
				Then(documentLine2), // process everthing after the %%
			util.HasPrefix,
			"%% \\section").
		// Simplify so %%section %%subsection etc can be used instead of \
		Match(
			documentSectionCmd,
			util.HasPrefix,
			"%%SECTION ", "%%SUBSECTION ", "%%SUBSUBSECTION ",
			"%%PARAGRAPH ", "%%SUBPARAGRAPH ",
			"%%MINISEC ").
		// These are documentSectionCmd's which have no arguments
		Match(
			documentSectionCmd,
			strings.HasPrefix,
			"%%CLEARPAGE").
		// Listings
		Match(listingModeCmd, util.Equals, "%%START", "%%STOP").
		// "%% " Normal documentation text
		Match(documentLine2, util.HasPrefix, "%%").
		// Prefix for Makefile, bash script documentation
		Match(documentLine3, util.HasPrefix, "#%%").
		// Lines with list these create a blank line
		Match(documentNewline, util.Equals, "%%", "#%%")
}
