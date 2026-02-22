package debug

import (
	"context"
	"github.com/peter-mount/retep/go/auxfile"
	"github.com/peter-mount/retep/go/cmd"
	"github.com/peter-mount/retep/go/logfile"
	"github.com/peter-mount/retep/go/util/file"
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
	flags.StringVarP(&logfile.ReportFile, "output", "o", "", "Output directory to write the report to")
	err := cobra.MarkFlagDirname(flags, "output")

	if err != nil {
		panic(err)
	}
	cmd.AddCommand(debugCommand)
}

func runDebugCommand(cmd *cobra.Command, args []string) error {
	return task.Of().
		// Tasks on every line
		Then(logfile.Counters).
		Then(logfile.OutputFiles).
		Then(logfile.Packages).
		Then(logfile.FatalError).
		Then(logfile.Errors).
		Then(logfile.Warnings).
		//
		Using(logfile.LogContext).
		Using(logfile.AddLogLine).
		Using(file.Scanner).
		Using(logfile.NewLogFile).
		Using(auxfile.ScanAuxFile).
		Using(auxfile.ScanAuxFile).
		Using(file.ScanArgs(args)).
		//
		Do(context.Background())
}
