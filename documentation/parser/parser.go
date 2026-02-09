package parser

import "context"

func Parser(ctx context.Context) error {
	// Configure ourselves
	phase1 := Of().
		Then(LogTask("Pass 1: Initialising")).
		Then(Of().
			// commands
			Match(DeclareRegexMacroTask, HasPrefix, RegexMacroPrefix).
			Match(DefineMacroTask, HasPrefix, DefineMacro).
			// Requirements
			Then(RequirePackage).
			// Scan each line
			Using(FileScanner).
			//Run this task against each source file
			Using(ScanArgs).
			// After this point, these get run once
			Using(MacroDefinitonsPhase1).
			Using(RetepColorPhase1))

	// Generate documentation
	phase2 := Of().
		// These should be ignored. If we do not do this then these
		// end up in the
		Match(nil, HasPrefix, RegexMacroPrefix, DefineMacro).
		// These match in this specific order, so changing the order can break things
		//
		Using(RetepColor).
		Using(MatchDocument).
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
