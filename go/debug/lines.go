package debug

import (
	"context"
	"errors"
	"fmt"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"os"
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
	FileName string
	lineNo   int
	lines    []string
	counters map[string]int
	packages map[string][]int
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
			FileName: state.FileName,
			lineNo:   0,
			lines:    nil,
			counters: make(map[string]int),
			packages: make(map[string][]int),
		}

		defer log.Close()

		fmt.Printf("Processing file: %s\n\n", log.FileName)

		return a.Do(context.WithValue(ctx, logFileKey, log))
	}
}

func (log *LogFile) Close() {
	log.Report(os.Stdout)
}

func AddLogLine(a task.Task) task.Task {
	return func(ctx context.Context) error {
		state := state2.GetState(ctx)
		log := GetLogFile(ctx)

		log.lineNo++

		// Keep last LogBufferSize lines in memory
		log.lines = append(log.lines, state.RawLine)
		for len(log.lines) > LogBufferSize {
			log.lines = log.lines[1:]
		}

		return a.Do(ctx)
	}
}

func (log *LogFile) GetLineNo() int {
	return log.lineNo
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
	return util.Join("", fmt.Sprintf(lineFormat, log.lineNo), fmt.Sprintf(f, a...))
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
		if match := regex.FindStringSubmatch(strings.Join(log.lines[i:], "")); match != nil {
			return i, match
		}
	}
	return LineNotFound, nil
}

func (log *LogFile) FindLast(regex *regexp.Regexp) (int, []string) {
	for i := len(log.lines) - 1; i > 0; i-- {
		if match := regex.FindStringSubmatch(strings.Join(log.lines[i:], "")); match != nil {
			return i, match
		}
	}
	return LineNotFound, nil
}

func (log *LogFile) GetCounter(n string) int {
	if c, exist := log.counters[n]; exist {
		return c
	}
	return 0
}

func (log *LogFile) IncrementCounter(n string) {
	if c, exist := log.counters[n]; exist {
		log.counters[n] = c + 1
	} else {
		log.counters[n] = 1
	}
}
