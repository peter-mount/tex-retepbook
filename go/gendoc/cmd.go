package gendoc

import (
	"context"
	"github.com/peter-mount/retep/go/cmd"
	"github.com/peter-mount/retep/go/distribution"
	document2 "github.com/peter-mount/retep/go/docs/document"
	"github.com/peter-mount/retep/go/docs/document/requirements"
	"github.com/peter-mount/retep/go/docs/index"
	"github.com/peter-mount/retep/go/docs/macros"
	"github.com/peter-mount/retep/go/regex"
	"github.com/peter-mount/retep/go/tex"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/file"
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
	distDir   string
)

func init() {
	flags := genDocCommand.Flags()
	flags.StringVarP(&indexFile, "output", "o", "", "Directory to write documentation to.")
	err := cobra.MarkFlagRequired(flags, "output")
	if err == nil {
		err = cobra.MarkFlagDirname(flags, "output")
	}

	if err == nil {
		flags.StringVarP(&indexFile, "dist", "d", "", "Distribution directory to write stripped packages to.")
		err = cobra.MarkFlagDirname(flags, "dist")
	}

	if err != nil {
		panic(err)
	}
	cmd.AddCommand(genDocCommand)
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
		Match(regex.DeclareRegexMacroTask, util.HasPrefix, util.RegexMacroPrefix).
		Match(index.DefineMacroTask, util.HasPrefix, util.DefineMacro).
		// These match in this specific order, so changing the order can break things
		Using(macros.MatchMacros).
		Using(document2.MatchDocument).
		// Finally anything else is source code.
		// Do not put anything between this and EndMatch()
		Then(document2.DocumentSourceLine).
		EndMatch().
		// ===================================
		// Scan each line
		Using(file.Scanner).
		// Create document
		Using(document2.NewDocument).
		// Create distribution version
		Using(distribution.Compile).
		//Run this util against each source file
		Using(file.ScanArgs(args)).
		Using(tex.RetepColorPhase1).
		Using(task.WithMatchContext).
		// Run the tasks twice to resolve forward references
		Repeat(2).
		//
		Using(index.NewIndex(indexFile, distDir)).
		//
		Do(context.Background())
}
