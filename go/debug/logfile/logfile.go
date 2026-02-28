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
	"os"
	"path/filepath"
	"strings"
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
	fileContext                                                    // Tracking context in the log
	fileExtensions dataset.Counter                                 // Counter of file extensions
	errors         util.SequentialMap[string, util.List[*Error]]   // Errors
	warnings       util.SequentialMap[string, util.List[*Warning]] // Warnings
	undefinedCites util.SequentialMap[string, util.List[string]]   // Undefined citations
	undefinedRefs  util.SequentialMap[string, util.List[string]]   // Undefined references
	alerts         util.List[*Alert]                               // Alerts
}

// FileStack returns the current stack as a comma separated list of file names
func (log *LogFile) FileStack() string {
	var s []string
	_ = log.fileStack.ForEach(func(i int, file *File) error {
		if file != nil {
			s = append(s, file.RelFileName())
		}
		return nil
	})
	return strings.Join(s, ", ")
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

	logFileTimestamp := ""
	if fi, err := os.Stat(log.LogFileName); err == nil {
		logFileTimestamp = fi.ModTime().Format("2006-01-02 15:04:05 Z07:00")
	}

	// Drain the file stack
	log.exitAllFiles()

	log.handleAlerts(ctx)

	report2.GetReport(ctx).
		Put("log", log).
		Put("logfile", util.StripCWD(log.LogFileName)).
		Put("logFileTimestamp", logFileTimestamp).
		Group("referenceIssues").
		//
		AddDataSet().
		FullWidth().
		Template("stringMultiRow").
		Class("undefinedRefs").
		Title("Undefined References").
		GroupBy("Reference").
		Blank("Reference").
		Merge("Line", ", ", "File").
		Style("File").CellWidth(25).End().
		Style("Line").CellWidth(8).AlignRight().End().
		Consume(log.getUndefinedRefs).
		Build().
		//
		AddDataSet().
		FullWidth().
		Template("stringMultiRow").
		Class("undefinedCites").
		Title("Undefined Citations").
		GroupBy("Citation").
		Blank("Citation").
		Style("File").CellWidth(25).End().
		Style("Line").CellWidth(8).AlignRight().End().
		Merge("Line", ", ", "File").
		Consume(log.getUndefinedCites).
		Build().
		//
		End().
		// errors/warnings
		Group("errors").
		//
		AddDataSet().
		FullWidth().
		Template("stringMultiRowLoc").
		Class("controlSequence").
		Title(" Undefined Control Sequences").
		NavTitle(" Undefined CS").
		GroupBy("Undefined Control Sequence").
		ExcludeDuplicate("File", "Line").
		Merge("Line", ", ", "File").
		Blank("Undefined Control Sequence").
		//Style("Undefined Control Sequence").CellWidth(25).End().
		Style("File").CellWidth(25).End().
		Style("Line").CellWidth(8).AlignRight().End().
		Consume(log.provideUndefinedControlSequence).
		Build().
		//
		AddDataSet().
		FullWidth().
		Template("stringMultiRowLoc").
		Class("controlSequence").
		Title(" Undefined PgfKeys Key").
		NavTitle(" Undefined pgfkeys").
		GroupBy("Undefined Key").
		ExcludeDuplicate("File", "Line").
		Merge("Line", ", ", "File").
		Blank("Undefined Key").
		Style("File").CellWidth(25).End().
		Style("Line").CellWidth(8).AlignRight().End().
		Consume(log.provideUnknownKey).
		Build().
		//
		AddDataSet().
		Template("stringMultiRowLoc").
		Class("errors").
		Title("Errors").
		Style("Id").Hidden().End().
		Style("Error").LeftBar().End().
		Style("File").CellWidth(20).End().
		Style("Line").CellWidth(3).AlignRight().End().
		GroupBy("Id").
		Consume(log.errorBreakdown).
		Build().
		//
		AddDataSet().
		Template("stringMultiRowLoc").
		Class("errors").
		Title("Warnings").
		Style("Id").Hidden().End().
		Style("Warning").LeftBar().End().
		Style("Page").CellWidth(3).AlignRight().End().
		Style("File").CellWidth(20).End().
		Style("Line").CellWidth(3).AlignRight().End().
		GroupBy("Id").
		//ExcludeDuplicate("Page", "File", "Line").
		//Merge("Line", ", ", "Page", "File").
		Consume(log.warningBreakdown).
		Build().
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

func (log *LogFile) getUndefinedRefs(consumer dataset.DataRowConsumer) {
	_ = log.undefinedRefs.ForEach(func(key string, l util.List[string]) error {
		for _, e := range l {
			s := strings.SplitN(e, ":", 2)
			lineNo := ""
			if len(s) == 2 {
				lineNo = s[1]
			}
			consumer(key, s[0], lineNo)
		}
		return nil
	})
}

func (log *LogFile) getUndefinedCites(consumer dataset.DataRowConsumer) {
	_ = log.undefinedCites.ForEach(func(key string, l util.List[string]) error {
		for _, e := range l {
			s := strings.SplitN(e, ":", 2)
			lineNo := ""
			if len(s) == 2 {
				lineNo = s[1]
			}
			consumer(key, s[0], lineNo)
		}
		return nil
	})
}
