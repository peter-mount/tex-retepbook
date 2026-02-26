package gendoc

import (
	"github.com/peter-mount/retep/go/gendoc/distribution"
	"github.com/peter-mount/retep/go/gendoc/document"
	"github.com/peter-mount/retep/go/gendoc/macros"
	"github.com/peter-mount/retep/go/gendoc/requirements"
	"github.com/peter-mount/retep/go/gendoc/text"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/tex"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"github.com/spf13/cobra"
)

func InitCommand(parentCmd *cobra.Command) error {
	return util.InitCommands(genDocCommand,
		document.InitCommand,
		distribution.InitCommand,
		util.AddCommand(parentCmd),
	)
}

var (
	genDocCommand = &cobra.Command{
		Use:   "gendoc",
		Short: "Generate TeX documentation of packages",
		Long:  "Generates TeX documentation of a package based on inline metadata.",
		Args:  cobra.MinimumNArgs(1),
		RunE: task.Of().
			// Requirements
			Then(requirements.RequirePackage).
			// ===================================
			// Non-matching tasks first
			// retep-color specific tasks
			Using(tex.RetepColor).
			Using(tex.PgfKeys).
			// ===================================
			// Start of matching %% style commands
			Using(text.Commands).
			// These match in this specific order, so changing the order can break things
			Using(macros.MatchMacros).
			Using(document.MatchDocument).
			// Finally anything else is source code.
			// Do not put anything between this and EndMatch()
			Then(document.DocumentSourceLine).
			EndMatch().
			// ===================================
			// Scan each line
			Using(state.ForEachLineInFile).
			// Create document
			Using(document.NewDocument).
			// Create distribution version
			Using(distribution.Compile).
			//Run this util against each source file
			Using(state.ForEachCommandArg).
			Using(tex.RetepColorPhase1).
			Using(task.WithMatchContext).
			// Run the tasks twice to resolve forward references
			Repeat(2).
			//
			Using(document.NewContent).
			Using(state.NewGlobalState).
			//
			RunCommand(),
	}
)
