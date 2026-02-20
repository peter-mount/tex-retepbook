package debug

import (
	"context"
	"flag"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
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
	lineNo      string           // Line number, from l.#### in log
	message     string           // Message after l.####
	explanation []string         // Explanation, message between !... l.###
	file        *File            // File reporting the error
	stack       util.List[*File] // File stack leading up to the error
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
	_ = log.fileStack.ForEach(func(_ int, file *File) error {
		err.stack.Add(file)
		return nil
	})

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
