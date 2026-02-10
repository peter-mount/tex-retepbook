package document

import "github.com/peter-mount/retep/go/util"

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
