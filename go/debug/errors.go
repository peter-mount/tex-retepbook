package debug

import (
	"context"
	"flag"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"slices"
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
	lineNo      string   // Line number, from l.#### in log
	message     string   // Message after l.####
	explanation []string // Explanation, message between !... l.###
	file        *File    // File reporting the error
	stack       []*File  // File stack leading up to the error
}

func newError(stack []*File, m map[string]*File, f *File) []*File {
	if f != nil {
		key := f.FileName()
		if _, exist := m[key]; !exist {
			m[key] = f
			stack = append(stack, f)
		}
	}
	return stack
}

func NewError(log *LogFile, lineNo, message string, explanation []string) *Error {
	// Create stack of files leading to this error
	var stack []*File
	m := make(map[string]*File)
	stack = newError(stack, m, log.CurrentFile)
	for _, f := range log.fileStack {
		stack = newError(stack, m, f)
	}
	// reverse it as the log stack is LIFO and we need the uppermost entry first
	slices.Reverse(stack)

	// Take the explanation list but wrap it at 75 chars
	var ex []string
	for _, e := range explanation {
		for len(e) > 75 {
			ex = append(ex, e[:75])
			e = e[75:]
		}
		if e != "" {
			ex = append(ex, e)
		}
	}

	return &Error{
		lineNo:      lineNo,
		message:     message,
		explanation: ex,
		file:        log.CurrentFile,
		stack:       stack,
	}
}

// Errors scans the log for errors
func Errors(ctx context.Context) error {
	log := GetLogFile(ctx)
	buf := log.LineBuffer

	startNo, errorMessage := buf.FindLast(errorRegex)
	if startNo == util.LineNotFound {
		return nil
	}

	txtError := NewError(log,
		errorMessage[pErrorLine], errorMessage[pErrorText2],
		buf.GetLines(startNo, LogBufferSize))

	if *verbose {
		log.Printf("Error %s:%s", txtError.message, txtError.lineNo)
	}

	log.errors.Replace(
		txtError.file.FileName(),
		func(key string, errors util.List[*Error]) util.List[*Error] {
			return append(errors, txtError)
		})

	log.stats.Increment("Errors")
	log.LineBuffer.Clear()
	return task.StopTask
}

func (log *LogFile) reportErrors(s util.ReportSection) {
	s.Headers("Error").
		SetLeft(0)

	first := true
	_ = log.errors.ForEach(func(k string, errors util.List[*Error]) error {
		return errors.ForEach(func(v *Error) error {
			if first {
				first = false
			} else {
				s.Separator()
			}

			for _, l := range v.explanation {
				s.Append(l)
			}

			s.Append("")
			s.Append("Possible locations of error:")

			for _, fi := range v.stack {
				l := v.lineNo
				if !IsFileValid(fi.FileName()) {
					l = "n/a"
				}
				s.Append(util.StripCWD(fi.FileName()) + ":" + l)
			}

			return nil
		})
	})
}
