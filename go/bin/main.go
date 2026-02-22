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
	"path/filepath"
)

func main() {
	rootCmd := &cobra.Command{
		Use: filepath.Base(os.Args[0]), // This sets the command name we executed as
	}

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
