package debug

import (
	"context"
	"github.com/peter-mount/retep/go/util"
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
		//
		StartOfLine().
		Append(`!`).WhiteSpace().
		Group(&pErrorText).Append(`.+`).End().
		//
		WhiteSpace().
		Group(nil).
		Append(`l\.`).
		Or().Append(`line`).
		End().
		WhiteSpace().
		//
		Group(&pErrorLine).Append(`[0-9]+`).End().
		WhiteSpace().
		Group(&pErrorText2).Append(`.+`).End().
		EndOfLine().
		MustCompile()
)

type Error struct {
	lineNo      string           // Line number, from l.#### in log
	message     string           // Message after l.####
	explanation []string         // Explanation, message between !... l.###
	file        *File            // File reporting the error
	stack       util.List[*File] // File stack leading up to the error
}

func (e *Error) RefLine() string {
	return util.Join(":", e.file.RelFileName(), e.lineNo)
}

func NewError(log *LogFile, lineNo, message string, explanation []string) *Error {
	err := &Error{
		lineNo:  lineNo,
		message: message,
		file:    log.CurrentFile,
	}

	// Take the explanation list but wrap it at 75 chars
	for _, e := range explanation {
		for len(e) > 75 {
			err.explanation = append(err.explanation, e[:75])
			e = e[75:]
		}
		if e != "" {
			err.explanation = append(err.explanation, e)
		}
	}

	// Create stack of files leading to this error
	err.stack.Add(log.CurrentFile)
	log.fileStack.AddToList(&err.stack)

	return err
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
	s.SetLeft(0)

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

func (log *LogFile) reportErrorBreakdown(s util.ReportSection) {
	s.Headers("#", "Error", "Location").
		SetLeft(1).
		SetLeft(2)

	var results util.SequentialMap[string, util.List[string]]
	_ = log.errors.ForEach(func(_ string, u util.List[*Error]) error {
		return u.ForEach(func(e *Error) error {
			// Default with message then use the first non "" line in explanation
			key := e.message
			for _, ex := range e.explanation {
				if ex != "" {
					key = ex
					break
				}
			}
			// Strip the leading ! on some errors
			key = strings.TrimSpace(key)
			key = strings.TrimPrefix(key, "!")
			key = strings.TrimSpace(key)

			// Get the first file containing the error
			f := e.stack.GetFirst()
			if f == nil {
				f = e.file
			}

			results.Replace(key, func(s string, u util.List[string]) util.List[string] {
				if FileNoSkip(f) {
					u.AddIfNotPresent(util.Join(":", f.RelFileName(), e.lineNo))
				}
				return u
			})
			return nil
		})
	})

	first := true
	_ = results.ForEach(func(k string, errors util.List[string]) error {
		if first {
			first = false
		} else {
			s.Separator()
		}

		c := strconv.Itoa(errors.Size())

		_ = errors.ForEach(func(v string) error {
			s.Append(c, k, v)
			c, k = "", ""
			return nil
		})

		if k != "" {
			s.Append(c, k, "No reference?")
		}

		return nil
	})

}
