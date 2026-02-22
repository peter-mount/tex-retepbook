package gendoc

import (
	"context"
	"github.com/peter-mount/retep/go/gendoc/distribution"
	"github.com/peter-mount/retep/go/gendoc/document"
	"github.com/peter-mount/retep/go/gendoc/macros"
	"github.com/peter-mount/retep/go/gendoc/requirements"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/tex"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"github.com/spf13/cobra"
)

var (
	genDocCommand = &cobra.Command{
		Use:   "gendoc",
		Short: "Generate TeX documentation of packages",
		Long:  "Generates TeX documentation of a package based on inline metadata.",
		Args:  cobra.MinimumNArgs(1),
		RunE:  runGenDocCommand,
	}

	indexFile string
)

func InitCommand(cmd *cobra.Command) error {
	return util.InitCommands(cmd,
		document.InitCommand,
		distribution.InitCommand,
	)
}

func runGenDocCommand(cmd *cobra.Command, args []string) error {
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
		// These match in this specific order, so changing the order can break things
		Using(macros.MatchMacros).
		Using(document.MatchDocument).
		// Finally anything else is source code.
		// Do not put anything between this and EndMatch()
		Then(document.DocumentSourceLine).
		EndMatch().
		// ===================================
		// Scan each line
		Using(state.Scanner).
		// Create document
		Using(document.NewDocument).
		// Create distribution version
		Using(distribution.Compile).
		//Run this util against each source file
		Using(state.ScanArgs(args)).
		Using(tex.RetepColorPhase1).
		Using(task.WithMatchContext).
		// Run the tasks twice to resolve forward references
		Repeat(2).
		//
		Using(document.NewContent).
		Using(state.NewGlobalState).
		//
		Do(context.Background())
}
