package debug

import (
	"github.com/peter-mount/retep/go/debug/auxfile"
	"github.com/peter-mount/retep/go/debug/idxfile"
	logfile2 "github.com/peter-mount/retep/go/debug/logfile"
	"github.com/peter-mount/retep/go/debug/nomencl"
	"github.com/peter-mount/retep/go/debug/report"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"github.com/spf13/cobra"
)

func InitCommand(parentCmd *cobra.Command) error {
	return util.InitCommands(debugCommand,
		report.InitCommand,
		logfile2.InitVerbose,
		util.AddCommand(parentCmd),
	)
}

var debugCommand = &cobra.Command{
	Use:   "debug [TeX .log files...]",
	Short: "Debug a TeX log file",
	Long:  "Parses a TeX log file and generates a HTML page describing it's contents, highlighting the important issues found within it.",
	Args:  cobra.MinimumNArgs(1),
	RunE: task.Of().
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
		Using(logfile2.Alerts).
		//
		EndMatch().
		Using(state.ForEachLineInFile).
		//
		Using(logfile2.NewLogFile).
		Using(nomencl.ScanNomenclFile).
		Using(idxfile.ScanIdxFiles).
		Using(auxfile.ScanAuxFile).
		Using(report.Manager).
		Using(state.ForEachCommandArg).
		//
		Using(state.NewGlobalState).
		RunCommand(),
}
