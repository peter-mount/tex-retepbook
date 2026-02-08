package parser

import "context"

func Parser(ctx context.Context) error {
	// Configure ourselves
	phase1 := Of().
		Then(LogTask("Pass 1: Initialising")).
		Then(InitRegex).
		Then(Of().
			// commands
			Match(DeclareRegexMacroTask, HasPrefix, RegexMacroPrefix).
			Match(DefineMacroTask, HasPrefix, DefineMacro).
			// Requirements
			Then(RequirePackage).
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
		// Start wide mode on first section
		Match(Of(DocumentSection, DocumentLine2), HasPrefix, "%% \\section").
		// "%% " Normal documentation text
		Match(DocumentLine2, HasPrefix, "%%").
		// Prefix for Makefile, bash script documentation
		Match(DocumentLine3, HasPrefix, "#%%").
		// Lines with list these create a blank line
		Match(DocumentNewline, Equals, "%%", "#%%").
		// Index the start of a packages docs
		Then(IndexPackage).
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
