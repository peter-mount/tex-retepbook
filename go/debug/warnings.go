package debug

import (
	"context"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/report"
	"github.com/peter-mount/retep/go/util/task"
	"regexp/syntax"
)

var (
	pWarningMessage int
	pWarningType    int // set with optional ref
	pWarningRef     int
	pWarningType2   int // Set when no ref
	pWarningPage    int // page number
	pWarningLine    int // line number
	pWarningDef     int // Sometimes set for references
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
		// For references this can be undefined
		WhiteSpace().
		Group(&pWarningDef).
		ToggleFlag(syntax.NonGreedy).Append(`.+`).End(). // non-greedy text
		End().
		WhiteSpace().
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
	lineNo      string           // Line number
	pageNo      string           // Page number
	message     string           // Message
	warningType string           // Reference, Hyper reference, Citation etc
	warningRef  string           // undefined for references
	warningDef  string           // undefined for references
	file        *File            // File reporting the Warning
	stack       util.List[*File] // File stack leading up to the Warning
}

func (w *Warning) LineRef() string {
	return util.Join(":", util.StripCWD(w.file.FileName()), w.lineNo)
}

func (w *Warning) LineNo() string {
	return w.lineNo
}

func (w *Warning) PageNo() string {
	return w.pageNo
}

func (w *Warning) Message() string {
	return w.message
}

func (w *Warning) WarningType() string {
	return w.warningType
}

func (w *Warning) WarningDef() string {
	return w.warningDef
}

func (w *Warning) WarningRef() string {
	return w.warningRef
}

func (w *Warning) File() *File {
	return w.file
}

func (w *Warning) Stack() util.List[*File] {
	return w.stack
}

func NewWarning(log *LogFile, match []string) *Warning {
	err := &Warning{
		lineNo:     match[pWarningLine],
		pageNo:     match[pWarningPage],
		message:    match[pWarningMessage],
		warningDef: match[pWarningDef],
		warningRef: match[pWarningRef],
		file:       log.CurrentFile,
	}

	if match[pWarningType] != "" {
		err.warningType = match[pWarningType]
	} else {
		err.warningType = match[pWarningType2]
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

	warning := NewWarning(log, match)

	if *verbose {
		log.Printf("Warning %s:%s", warning.message, warning.lineNo)
	}

	key := warning.file.FileName()

	log.warnings.Replace(key, func(_ string, list util.List[*Warning]) util.List[*Warning] {
		return append(list, warning)
	})

	log.stats.Increment("Warnings")

	if warning.WarningDef() == warningUndefined && warning.WarningRef() != "" {

		replacer := func(_ string, u util.List[string]) util.List[string] {
			u.AddIfNotPresent(warning.LineRef())
			return u
		}

		switch warning.WarningType() {
		case "Reference", "Hyper reference":
			log.undefinedRefs.Replace(warning.WarningRef(), replacer)

		case "Citation":
			log.undefinedCites.Replace(warning.WarningRef(), replacer)
		}
	}

	log.LineBuffer.Clear()
	return task.StopTask
}

const (
	warningUndefined = "undefined"
)

func reportRefWarnings(label string, m util.SequentialMap[string, util.List[string]]) func(s report.ReportSection) {
	return func(s report.ReportSection) {
		s.Headers(label, "Location").
			SetLeft(0).
			SetLeft(1)

		first := true
		_ = m.ForEach(func(k string, warnings util.List[string]) error {
			if first {
				first = false
			} else {
				s.Separator()
			}
			return warnings.ForEach(func(v string) error {
				s.Append(k, v)
				k = ""
				return nil
			})
		})
	}
}

func (log *LogFile) reportWarnings(s report.ReportSection) {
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
