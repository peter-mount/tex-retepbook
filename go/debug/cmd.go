package debug

import (
	"context"
	"github.com/peter-mount/retep/go/cmd"
	"github.com/peter-mount/retep/go/debug/auxfile"
	"github.com/peter-mount/retep/go/util/file"
	"github.com/peter-mount/retep/go/util/task"
	"github.com/spf13/cobra"
)

var (
	reportFile string
)

var debugCommand = &cobra.Command{
	Use:   "debug [TeX .log files...]",
	Short: "Debug a TeX log file",
	Long:  "Parses a TeX log file and generates a HTML page describing it's contents, highlighting the important issues found within it.",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runDebugCommand,
}

func init() {
	flags := debugCommand.Flags()
	flags.StringVarP(&reportFile, "output", "o", "", "Output directory to write the report to")
	err := cobra.MarkFlagDirname(flags, "output")

	if err != nil {
		panic(err)
	}
	cmd.AddCommand(debugCommand)
}

func runDebugCommand(cmd *cobra.Command, args []string) error {
	return task.Of().
		// Tasks on every line
		Then(Counters).
		Then(OutputFiles).
		Then(Packages).
		Then(FatalError).
		Then(Errors).
		Then(Warnings).
		//
		Using(LogContext).
		Using(AddLogLine).
		Using(file.Scanner).
		Using(NewLogFile).
		Using(auxfile.ScanAuxFile).
		Using(auxfile.ScanAuxFile).
		Using(file.ScanArgs(args)).
		//
		Do(context.Background())
}
