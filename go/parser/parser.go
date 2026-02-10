package parser

import (
	"context"
	"github.com/peter-mount/retep/go/distribution"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/index"
	"github.com/peter-mount/retep/go/macros"
	"github.com/peter-mount/retep/go/regex"
	"github.com/peter-mount/retep/go/tex"
	"github.com/peter-mount/retep/go/util"
)

func Parser(ctx context.Context) error {
	// Configure ourselves
	phase1 := util.Of().
		Then(util.LogTask("Pass 1: Initialising")).
		Then(util.Of().
			// commands
			Match(regex.DeclareRegexMacroTask, util.HasPrefix, util.RegexMacroPrefix).
			Match(index.DefineMacroTask, util.HasPrefix, util.DefineMacro).
			// Requirements
			Then(document.RequirePackage).
			// Scan each line
			Using(util.FileScanner).
			//Run this util against each source file
			Using(util.ScanArgs).
			// After this point, these get run once
			Using(macros.MacroDefinitionsPhase1).
			Using(tex.PgfKeysPhase1).
			Using(tex.RetepColorPhase1))

	// Generate documentation
	phase2 := util.Of().
		// ===================================
		// Non-matching tasks first
		// Index the start of a packages docs
		Then(document.IndexPackage).
		// retep-color specific tasks
		Using(tex.RetepColor).
		// ===================================
		// Start of matching %% style commands
		// These should be ignored. If we do not do this then these
		// end up in the
		Match(func(_ context.Context) error {
			return util.AbortTask
		}, util.Equals, "%%ABORT").
		Match(nil, util.HasPrefix, util.RegexMacroPrefix, util.DefineMacro).
		// These match in this specific order, so changing the order can break things
		Using(macros.MatchMacros).
		Using(document.MatchDocument).
		// Finally anything else is source code.
		// Do not put anything between this and EndMatch()
		Then(document.DocumentSourceLine).
		EndMatch().
		// ===================================
		// Scan each line
		Using(util.FileScanner).
		// Create document
		Using(document.NewDocument).
		// Create distribution version
		Using(distribution.Compile).
		//Run this util against each source file
		Using(util.ScanArgs).
		RunFirst(util.LogTask("Pass 2: Generating documentation"))

	return util.Of(phase1, phase2).Do(ctx)
}
