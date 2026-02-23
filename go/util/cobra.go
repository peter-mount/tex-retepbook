package util

import (
	"github.com/spf13/cobra"
)

type InitCommand func(*cobra.Command) error

func InitCommands(parentCmd *cobra.Command, cmds ...InitCommand) error {
	for _, cmd := range cmds {
		if err := cmd(parentCmd); err != nil {
			return err
		}
	}
	return nil
}

func AddCommand(parentCmd *cobra.Command) InitCommand {
	return func(cmd *cobra.Command) error {
		parentCmd.AddCommand(cmd)
		return nil
	}
}

var (
	verbose bool
)

func InitVerbose(cmd *cobra.Command) error {
	flags := cmd.PersistentFlags()
	flags.BoolVarP(&verbose, "verbose", "v", false, "Show verbose debug output")

	return nil
}

func IsVerbose() bool {
	return verbose
}
