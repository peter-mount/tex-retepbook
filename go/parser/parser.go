package parser

import (
	"context"
	"github.com/peter-mount/retep/go/distribution"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/document/requirements"
	"github.com/peter-mount/retep/go/index"
	"github.com/peter-mount/retep/go/macros"
	"github.com/peter-mount/retep/go/regex"
	"github.com/peter-mount/retep/go/tex"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/file"
	"github.com/peter-mount/retep/go/util/task"
)

func Parser(ctx context.Context) error {
	// Configure ourselves
	phase1 := task.Of().
		Then(task.LogTask("Pass 1: Initialising")).
		Then(task.Of().
			// Requirements
			Then(requirements.RequirePackage).
			// commands
			Match(regex.DeclareRegexMacroTask, util.HasPrefix, util.RegexMacroPrefix).
			Match(index.DefineMacroTask, util.HasPrefix, util.DefineMacro).
			// Scan each line
			Using(file.Scanner).
			//Run this util against each source file
			Using(file.ScanArgs).
			// After this point, these get run once
			Using(macros.MatchMacrosPhase1).
			Using(tex.RetepColorPhase1))

	// Generate documentation
	phase2 := task.Of().
		// ===================================
		// Non-matching tasks first
		// Index the start of a packages docs
		Then(document.IndexPackage).
		// retep-color specific tasks
		Using(tex.RetepColor).
		Using(tex.PgfKeys).
		// ===================================
		// Start of matching %% style commands
		// These should be ignored. If we do not do this then these
		// end up in the
		Match(func(_ context.Context) error {
			return task.AbortTask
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
		Using(file.Scanner).
		// Create document
		Using(document.NewDocument).
		// Create distribution version
		Using(distribution.Compile).
		//Run this util against each source file
		Using(file.ScanArgs).
		RunFirst(task.LogTask("Pass 2: Generating documentation"))

	return task.Of(phase1, phase2).Do(ctx)
}
