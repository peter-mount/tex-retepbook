package debug

import (
	"context"
	"errors"
	"fmt"
	"github.com/peter-mount/retep/go/cmd"
	"github.com/peter-mount/retep/go/debug/auxfile"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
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
	logFileSize  = "Log size"
	filesOpened  = "Filed read"
	filesWritten = "Files written"
	fatalError   = "Fatal Errors"
)

type LogFile struct {
	LogFileName    string                                          // Log File
	BaseDir        string                                          // Base path to LogFileName
	State          *state2.State                                   // State
	Aux            *auxfile.Aux                                    // Aux file
	LineBuffer     util.LineBuffer                                 // Buffer of lines being processed
	concatNext     bool                                            // if true then we wait for the next line before passing to consumers
	stats          util.Counter                                    // Statistics
	counters       util.Counter                                    // map of our counters and their values
	packages       util.StringMap[[]*File]                         //Map of packages and the line numbers in log file they were referenced
	texFiles       util.StringMap[*File]                           // Map of tex files processed and the line numbers in log file they were referenced
	outputFiles    util.Counter                                    // map of files written to
	CurrentFile    *File                                           // Name of current tex file
	fileStack      util.Stack[*File]                               // stack of files
	fileExtensions util.Counter                                    // Counter of file extensions
	errors         util.SequentialMap[string, util.List[*Error]]   // Errors
	warnings       util.SequentialMap[string, util.List[*Warning]] // Warnings
	undefinedCites util.SequentialMap[string, util.List[string]]   // Undefined citations
	undefinedRefs  util.SequentialMap[string, util.List[string]]   // Undefined references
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

		if absPath, err := filepath.Abs(log.LogFileName); err == nil {
			log.LogFileName = absPath
		}
		log.BaseDir = filepath.Dir(log.LogFileName)

		if pwd, err := os.Getwd(); err == nil {
			if strings.HasPrefix(log.BaseDir, pwd) {
				log.BaseDir = log.BaseDir[len(pwd):]
				if strings.HasPrefix(log.BaseDir, string(filepath.Separator)) {
					log.BaseDir = "." + log.BaseDir
				}
			}
		}

		if cmd.IsVerbose() {
			log.enterFile(log.LogFileName)
		}

		defer log.Close()

		return a.Do(context.WithValue(ctx, logFileKey, log))
	}
}

func (log *LogFile) Close() {
	err := log.Report()
	if err != nil {
		panic(err)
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
