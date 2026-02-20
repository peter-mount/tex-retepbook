package debug

import (
	"context"
	"errors"
	"fmt"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	logFileKey = "LogFile"

	LogBufferSize = 12

	LineNotFound = -1

	lineFormat = "%06d: "

	keyFormat     = "%16.16s "
	headingFormat = "%s\n"
	stringFormat  = keyFormat + "%s\n"
	intFormat     = keyFormat + "% 5d\n"
	intVarFormat  = keyFormat + "% 5d %v"
)

type LogFile struct {
	LogFileName    string                               // Log File
	BaseDir        string                               // Base path to LogFileName
	lines          []string                             // Last LogBufferSize lines of file
	logLineCount   int                                  // line count of log file
	concatNext     bool                                 // if true then we wait for the next line before passing to consumers
	counters       util.Counter                         // map of our counters and their values
	packages       map[string][]*File                   //Map of packages and the line numbers in log file they were referenced
	texFiles       util.StringMap[*File]                // Map of tex files processed and the line numbers in log file they were referenced
	outputFiles    util.Counter                         // map of files written to
	CurrentFile    *File                                // Name of current tex file
	fileStack      util.Stack[*File]                    // stack of files
	fileExtensions util.Counter                         // Counter of file extensions
	errors         util.SequentialMap[string, []*Error] // Errors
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

		log := &LogFile{
			LogFileName:    state.FileName,
			counters:       make(util.Counter),
			packages:       make(map[string][]*File),
			texFiles:       make(util.StringMap[*File]),
			outputFiles:    make(util.Counter),
			fileExtensions: make(util.Counter),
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

		if *verbose {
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
	return log.logLineCount
}

func (log *LogFile) GetLine(i int) string {
	if i < 0 || i > len(log.lines) {
		return ""
	}
	return log.lines[i]
}

func (log *LogFile) GetLines(s, e int) []string {
	if s > e {
		panic(fmt.Errorf("GetLines(%d,%d) start after end", s, e))
	}

	s, e = max(0, s), max(0, e)
	l := len(log.lines) - 1
	s, e = min(s, l), min(e, l)

	var r []string
	for i := s; i <= e; i++ {
		r = append(r, log.lines[i])
	}
	return r
}

func (log *LogFile) Clear() {
	log.lines = nil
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

func (log *LogFile) Size() int {
	return len(log.lines)
}

func (log *LogFile) CurrentLine() string {
	return log.GetLine(len(log.lines) - 1)
}

func (log *LogFile) FindFirst(regex *regexp.Regexp) (int, []string) {
	for i := 0; i < len(log.lines); i++ {
		if match := regex.FindStringSubmatch(strings.Join(log.lines[i:], " ")); match != nil {
			return i, match
		}
	}
	return LineNotFound, nil
}

func (log *LogFile) FindLast(regex *regexp.Regexp) (int, []string) {
	for i := len(log.lines) - 1; i > 0; i-- {
		if match := regex.FindStringSubmatch(strings.Join(log.lines[i:], " ")); match != nil {
			return i, match
		}
	}
	return LineNotFound, nil
}
