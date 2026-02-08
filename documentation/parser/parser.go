package parser

import "context"

func Parser(ctx context.Context) error {
	// Configure ourselves
	phase1 := Of().
		Then(LogTask("Pass 1: Initialising")).
		Then(InitRegex).
		Then(Of().
			Match(DeclareRegexMacroTask, HasPrefix, RegexMacroPrefix).
			Match(DefineMacroTask, HasPrefix, DefineMacro).
			// Scan each line
			Using(FileScanner).
			//Run this task against each source file
			Using(ScanArgs))

	// Generate documentation
	phase2 := Of().
		// These should be ignored. If we do not do this then these
		// end up in the
		Match(nil, HasPrefix, RegexMacroPrefix, DefineMacro).
		// These match in this specific order, so changing the order can break things
		//
		// %%% documents a line as is but with trailing space removed
		Match(DocumentLineRaw, HasPrefix, "%%%").
		// "%% " Normal documentation text
		Match(DocumentLine(2), HasPrefix, "%%").
		// Prefix for Makefile, bash script documentation
		Match(DocumentLine(3), HasPrefix, "#%%").
		// Lines with list these create a blank line
		Match(DocumentNewline, Equals, "%%", "#%%").
		// Finally anything else is source code
		Then(DocumentSourceLine).
		// End of the matching
		EndMatch().
		// Scan each line
		Using(FileScanner).
		// Create document
		Using(NewDocument).
		// Create distribution version
		Using(Compile).
		//Run this task against each source file
		Using(ScanArgs).
		RunFirst(LogTask("Pass 2: Generating documentation"))

	return Of(phase1, phase2).Do(ctx)
}

/*
func (w *Writer) ParseLine(line string) (err error) {
	trimmed := strings.TrimSpace(line)

	switch {
	case HasPrefix(trimmed, DefineMacro):
		w.index.
			AddDef("% From " + w.srcFile).
			AddDef(trimmed[len(DefineMacro):])

	case HasPrefix(trimmed, RegexMacroPrefix):
		return w.ParseRegex(trimmed)

	// Blank line for the documentation text
	case trimmed == "%%",
		trimmed == "#%%":
		w.Writeln()

	// %%% means everything after the %%% as-is, although we do trim trailimg space
	case strings.HasPrefix(trimmed, "%%%"):
		w.Writeln(trimmed[3:])

	// Lines starting with %% are documentation text
	case HasPrefix(trimmed, "%%"):
		w.Writeln(strings.TrimSpace(trimmed[2:]))

	// Lines starting #%% are also documentation, e.g. Makefile, shell scripts etc
	case HasPrefix(trimmed, "#%%"):
		w.Writeln(strings.TrimSpace(trimmed[3:]))

	default:
		matches := w.ScanRegex(trimmed)
		if len(matches) == 0 {
			w.Listing(line)
		} else {
			w.ListingRef(line, strings.Join(matches, ""))
		}
	}

	return
}
*/
