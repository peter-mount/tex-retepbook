package debug

import (
	"context"
	"github.com/peter-mount/retep/go/cmd"
	"github.com/peter-mount/retep/go/debug/auxfile"
	logfile2 "github.com/peter-mount/retep/go/debug/logfile"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util/task"
	"github.com/spf13/cobra"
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
	flags.StringVarP(&logfile2.ReportFile, "output", "o", "", "Output directory to write the report to")
	err := cobra.MarkFlagDirname(flags, "output")

	if err != nil {
		panic(err)
	}
	cmd.AddCommand(debugCommand)
}

func runDebugCommand(cmd *cobra.Command, args []string) error {
	return task.Of().
		// Tasks on every line
		Then(logfile2.Counters).
		Then(logfile2.OutputFiles).
		Then(logfile2.Packages).
		Then(logfile2.FatalError).
		Then(logfile2.Errors).
		Then(logfile2.Warnings).
		//
		Using(logfile2.LogContext).
		Using(logfile2.AddLogLine).
		Using(state.Scanner).
		Using(logfile2.NewLogFile).
		Using(auxfile.ScanAuxFile).
		Using(auxfile.ScanAuxFile).
		Using(state.ScanArgs(args)).
		//
		Do(context.Background())
}
