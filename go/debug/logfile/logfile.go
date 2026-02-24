package logfile

import (
	"context"
	"errors"
	"fmt"
	"github.com/peter-mount/retep/go/debug/auxfile"
	report2 "github.com/peter-mount/retep/go/debug/report"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"github.com/peter-mount/retep/go/util/task"
	"path/filepath"
)

const (
	logFileKey = "LogFile"

	LogBufferSize = 12

	lineFormat = "%06d: "

	logLineCount = "Log lines"
	filesOpened  = "Filed read"
	fatalError   = "Fatal Errors"
	filesWritten = "Files written"
)

type LogFile struct {
	LogFileName    string                                          // Log File
	BaseDir        string                                          // Base path to LogFileName
	State          *state2.State                                   // State
	Aux            *auxfile.Aux                                    // Aux file
	LineBuffer     util.LineBuffer                                 // Buffer of lines being processed
	concatNext     bool                                            // if true then we wait for the next line before passing to consumers
	stats          dataset.Counter                                 // Statistics
	counters       dataset.Counter                                 // map of our counters and their values
	packages       util.StringMap[[]*File]                         //Map of packages and the line numbers in log file they were referenced
	texFiles       util.StringMap[*File]                           // Map of tex files processed and the line numbers in log file they were referenced
	outputFiles    dataset.Counter                                 // map of files written to
	CurrentFile    *File                                           // Name of current tex file
	fileStack      util.Stack[*File]                               // stack of files
	fileExtensions dataset.Counter                                 // Counter of file extensions
	errors         util.SequentialMap[string, util.List[*Error]]   // Errors
	warnings       util.SequentialMap[string, util.List[*Warning]] // Warnings
	undefinedCites util.SequentialMap[string, util.List[string]]   // Undefined citations
	undefinedRefs  util.SequentialMap[string, util.List[string]]   // Undefined references
}

func (log *LogFile) Errors() *util.SequentialMap[string, util.List[*Error]] {
	return &log.errors
}

func (log *LogFile) Warnings() *util.SequentialMap[string, util.List[*Warning]] {
	return &log.warnings
}

func (log *LogFile) TexFiles() util.StringMap[*File] {
	return log.texFiles
}

func (log *LogFile) OutputFiles() *dataset.Counter {
	return &log.outputFiles
}

func GetLogFile(ctx context.Context) *LogFile {
	if log, ok := ctx.Value(logFileKey).(*LogFile); ok {
		return log
	}
	return nil
}

func NewLogFile(a task.Task) task.Task {
	return func(ctx context.Context) error {
		state := state2.GetState(ctx)
		aux := auxfile.GetAux(ctx)

		log := &LogFile{
			LogFileName: state.FileName,
			LineBuffer:  util.NewLineBuffer(LogBufferSize),
			State:       state,
			Aux:         aux,
		}

		log.LogFileName = util.AbsPath(log.LogFileName)
		log.BaseDir = util.StripCWD(filepath.Dir(log.LogFileName))

		if util.IsVerbose() {
			log.enterFile(log.LogFileName)
		}

		defer log.Close(ctx)
		return a.Do(context.WithValue(ctx, logFileKey, log))
	}
}

func (log *LogFile) GetLineNo() int {
	return log.stats.Get(logLineCount)
}

func (log *LogFile) Sprintf(f string, a ...any) string {
	return util.Join("", fmt.Sprintf(lineFormat, log.GetLineNo()), fmt.Sprintf(f, a...))
}

func (log *LogFile) Printf(f string, a ...any) {
	fmt.Println(log.Sprintf(f, a...))
}

func (log *LogFile) Errorf(f string, a ...any) error {
	return errors.New(log.Sprintf(f, a...))
}

func (log *LogFile) Close(ctx context.Context) {
	// Tally the number of files written
	log.stats.Set(filesWritten, log.outputFiles.Size())

	report2.GetReport(ctx).
		Put("log", log).
		Put("logfile", util.StripCWD(log.LogFileName)).
		//Put("stats", log.stats).
		Group("references").
		Add(dataset.NewDataSet(&log.undefinedRefs, // Must pass address else Size() is inaccessible
								"seqMapListLoc",
								"undefinedRefs",
								"Undefined References",
								"Reference", "Location")).
		Add(dataset.NewDataSet(&log.undefinedCites, // Must pass address else Size() is inaccessible
			"seqMapListLoc",
			"undefinedCites",
			"Undefined Citations",
			"Citation", "Location")).
		End().
		// errors/warnings
		Group("errors").
		AddDataSet().
		//
		FullWidth().
		Template("stringMultiRowLoc").
		Class("controlSequence").
		Title(" Control Sequence").
		GroupBy("Control Sequence").
		Blank("Control Sequence").
		Style("Control Sequence").CellWidth(25).End().
		ExcludeDuplicate("File", "Line").
		Merge("File", "Line", ", ").
		Consume(log.provideUndefinedControlSequence).
		Build().
		//
		Add(dataset.NewDataSet(log.reportErrorBreakdown(),
			"stringMultiRowLoc",
			"errors",
			"Errors",
			"Error", "Location")).
		Add(dataset.NewDataSet(log.reportWarnings(),
			"stringMultiRowLoc",
			"warnings",
			"Warnings",
			"Warning", "Page", "Location")).
		End().
		//
		Group("files").
		AddDataSet().
		Template("stringMultiRow").
		Class("logFileList").
		Title("Files Opened").
		GroupBy("File").
		Blank("File").
		Header("Opens").
		Header("Opened by").
		Consume(log.filesOpened).
		Build().
		//
		//Add(dataset.NewDataSet(log.reportFiles(), "logFileList", "logFileList", "Files Opened")).
		End().
		// Statistics
		Group("statistics").
		Add(log.stats.DataSet("Stats", "Statistic", "Count")).
		Add(log.counters.DataSet("Counters", "Counter", "Count")).
		End()
}
