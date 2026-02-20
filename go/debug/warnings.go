package debug

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"regexp/syntax"
)

var (
	pWarningMessage int
	pWarningType    int
	pWarningType2   int
	pWarningRef     int
	pWarningPage    int
	pWarningLine    int
	warningRegex    = regex.New().
		//
		Append(`LaTeX Warning:`).WhiteSpace().
		Group(&pWarningMessage).
		// Citation, Hyper reference, Reference etc
		Group(nil).
		// pWarningType
		Group(&pWarningType).
		Append(`[A-Z][a-zA-Z ]+[a-zA-Z]`).
		End().
		// Optional Reference
		WhiteSpace().
		Append("[`']").Group(&pWarningRef).Append(`[^']+`).End().Append(`'`).
		Or().
		// pWarningType
		Group(&pWarningType2).
		Append(`[A-Z][a-zA-Z]+`).
		End().
		End().
		WhiteSpace().
		//
		// on page nnn
		OptionalGroup(nil).
		Append("on page").WhiteSpace().
		Group(&pWarningPage).Append(`[0-9]+`).End().
		End().
		//
		ToggleFlag(syntax.NonGreedy).Append(`.+`).End(). // non-greedy text
		// on input line nnn
		OptionalGroup(nil).
		Append("on input line").WhiteSpace().
		Group(&pWarningLine).Append(`[0-9]+`).End().
		End().
		// Seems warnings end with .
		Append(`\.`).
		End(). // pWarningMessage
		MustCompile()
)

type Warning struct {
	lineNo  string           // Line number
	message string           // Message
	file    *File            // File reporting the Warning
	stack   util.List[*File] // File stack leading up to the Warning
}

func NewWarning(log *LogFile, match []string) *Warning {
	err := &Warning{
		lineNo:  match[pWarningLine],
		message: match[pWarningMessage],
		file:    log.CurrentFile,
	}

	// Create stack of files leading to this Warning
	err.stack.Add(log.CurrentFile)
	log.fileStack.AddToList(&err.stack)

	return err
}

// Warnings scans the log for Warnings
func Warnings(ctx context.Context) error {
	log := GetLogFile(ctx)
	buf := log.LineBuffer

	startNo, match := buf.FindLast(warningRegex)
	if startNo == util.LineNotFound {
		return nil
	}

	fmt.Printf(
		"Warning:\ntext %q\ntype %q\n ref %q\nline %q\n",
		match[pWarningMessage],
		match[pWarningType],
		match[pWarningRef],
		match[pWarningLine],
	)

	txtWarning := NewWarning(log, match)

	if *verbose {
		log.Printf("Warning %s:%s", txtWarning.message, txtWarning.lineNo)
	}

	log.warnings.Replace(
		txtWarning.file.FileName(),
		func(key string, Warnings util.List[*Warning]) util.List[*Warning] {
			return append(Warnings, txtWarning)
		})

	log.stats.Increment("Warnings")
	log.LineBuffer.Clear()
	return task.StopTask
}

func (log *LogFile) reportWarnings(s util.ReportSection) {
	s.SetLeft(0)

	first := true
	_ = log.warnings.ForEach(func(k string, warnings util.List[*Warning]) error {
		return warnings.ForEach(func(v *Warning) error {
			if first {
				first = false
			} else {
				s.Separator()
			}
			s.Append(v.message)

			s.Append("")
			s.Append("Possible locations of warning:")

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
