package debug

import (
	"context"
	"flag"
	"fmt"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"strconv"
	"strings"
)

var (
	pErrorText  int
	pErrorLine  int
	pErrorText2 int
	errorRegex  = regex.New().
			StartOfLine().
			Append(`!`).WhiteSpace().
			Group(&pErrorText).Append(`.+`).End().
			Append(`l\.`).
			Group(&pErrorLine).Append(`[0-9]+`).End().
			WhiteSpace().
			Group(&pErrorText2).Append(`.+`).End().
			EndOfLine().
			MustCompile()

	errorFlag = flag.Bool("errors", false, "Show errors")
)

type Error struct {
	file        *File
	lineNo      string
	message     string
	explanation []string
}

func (e *Error) string() []string {
	return []string{
		fmt.Sprintf("%s:%s:Error %s", e.file.FileName, e.lineNo, e.message),
	}
}

func (e *Error) String() string {
	s := e.string()

	for _, l := range e.explanation {
		if len(l) > 0 {
			s = append(s, e.explanation[0])
			break
		}
	}
	return strings.Join(s, "\n")
}

func (e *Error) Explain() string {
	l := e.string()
	l = append(l, e.explanation...)
	l = append(l, "File path:",
		fmt.Sprintf("%s:%s Error at this location", e.file.FileName, e.lineNo))

	for i, fi := range e.file.Includes {
		l = append(l, fi.String()+" caller "+strconv.Itoa(i+1))
	}

	l = append(l, "", "-----")

	return strings.Join(l, "\n")
}

func NewError(log *LogFile, lineNo, message string, explanation []string) *Error {
	return &Error{
		file:        log.CurrentFile,
		lineNo:      lineNo,
		message:     message,
		explanation: explanation,
	}
}

func Errors(ctx context.Context) error {
	log := GetLogFile(ctx)

	startNo, errorMessage := log.FindLast(errorRegex)
	if startNo == LineNotFound {
		return nil
	}

	txtError := NewError(log,
		errorMessage[pErrorLine], errorMessage[pErrorText2],
		log.GetLines(startNo+1, LogBufferSize))

	if *errorFlag {
		fmt.Println(txtError.Explain())
	}

	log.Counters.Increment("Errors")
	log.Clear()
	return task.StopTask
}
