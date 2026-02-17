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
	return task.Of().
		// Requirements
		Then(requirements.RequirePackage).
		// ===================================
		// Non-matching tasks first
		// retep-color specific tasks
		Using(tex.RetepColor).
		Using(tex.PgfKeys).
		// ===================================
		// Start of matching %% style commands
		Match(regex.DeclareRegexMacroTask, util.HasPrefix, util.RegexMacroPrefix).
		Match(index.DefineMacroTask, util.HasPrefix, util.DefineMacro).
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
		Using(tex.RetepColorPhase1).
		Using(task.WithMatchContext).
		// Run the tasks twice to resolve forward references
		Repeat(2).
		Do(ctx)
}
