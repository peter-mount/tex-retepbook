package main

import (
	"fmt"
	"github.com/peter-mount/retep/go/debug"
	_ "github.com/peter-mount/retep/go/debug"
	"github.com/peter-mount/retep/go/gendoc"
	_ "github.com/peter-mount/retep/go/gendoc"
	"github.com/peter-mount/retep/go/util"
	"github.com/spf13/cobra"
	"os"
)

func main() {
	rootCmd := &cobra.Command{}

	err := util.InitCommands(rootCmd,
		util.InitVerbose,
		gendoc.InitCommand,
		debug.InitCommand,
	)

	if err == nil {
		err = rootCmd.Execute()
	}

	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
