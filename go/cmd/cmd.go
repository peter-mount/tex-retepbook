package cmd

import (
	"github.com/peter-mount/retep/go/gendoc"
	"github.com/peter-mount/retep/go/util"
	"github.com/spf13/cobra"
)

var (
	rootCmd = &cobra.Command{}
)

func init() {
	if err := util.InitCommands(rootCmd,
		util.InitVerbose,
		gendoc.InitCommand,
	); err != nil {
		panic(err)
	}
}

func Execute() error {
	return rootCmd.Execute()
}

func AddCommand(cmds ...*cobra.Command) {
	rootCmd.AddCommand(cmds...)
}
