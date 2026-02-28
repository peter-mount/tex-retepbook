package logfile

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"regexp/syntax"
	"slices"
	"sort"
	"strings"
)

var (
	pWarningSource  int
	pWarningMessage int
	pWarningType    int // set with optional ref
	pWarningRef     int
	pWarningType2   int // Set when no ref
	pWarningPage    int // page number
	pWarningLine    int // line number
	pWarningDef     int // Sometimes set for references
	warningRegex    = regex.New().
		//
		OneOf(&pWarningSource,
			`LaTeX Warning:`,
			`Package hyperref Warning:`,
			`Package biblatex Warning:`,
		).
		WhiteSpace().
		Group(&pWarningMessage).
		// Citation, Hyper reference, Reference etc
		Group(nil).
		// pWarningType
		Group(&pWarningType).Append(`[A-Z][a-zA-Z ]+[a-zA-Z]`).End().
		// Optional Reference `ref' or 'ref'
		WhiteSpace().Append("[`']").Group(&pWarningRef).Append(`[^']+`).End().Append(`'`).
		//
		Or().
		// pWarningType
		Group(&pWarningType2).Append(`[A-Z][a-zA-Z]+`).End().
		//
		End(). // nil group citation, hyper ref etc
		//
		WhiteSpace().
		End(). // pWarningMessage
		//
		// on page nnn
		OptionalGroup(nil).
		Append("on page").WhiteSpace().
		Group(&pWarningPage).Append(`[0-9]+`).End().
		End().
		//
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
		MustCompile()
)

type Warning struct {
	lineNo      string           // Line number
	origLineNo  string           // Line number before merging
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

func (w *Warning) Key() string {
	return util.JoinNonBlank(" ", w.Message(), w.warningDef)
}

func NewWarning(log *LogFile, match []string) *Warning {
	err := &Warning{
		lineNo:     match[pWarningLine],
		origLineNo: match[pWarningLine],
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

	// Check if this is an alert
	// Use element 0 of match as that is the full text rather than a subset
	log.handleAlert(match[0], alertableWarning)

	// Now the warning
	warning := NewWarning(log, match)

	if util.IsVerbose() {
		log.Printf("Warning %s:%s\n%s\n%s",
			warning.message, warning.lineNo,
			log.CurrentFile.FileName(),
			log.FileStack())
	}

	key := warning.Key()

	log.warnings.Replace(key, func(_ string, list util.List[*Warning]) util.List[*Warning] {
		return append(list, warning)
	})

	log.stats.Increment("Warnings")

	if warning.WarningRef() != "" {

		replacer := func(_ string, u util.List[string]) util.List[string] {
			u.AddIfNotPresent(warning.LineRef())
			return u
		}

		switch warning.WarningType() {
		case "Reference", "Hyper reference":
			log.undefinedRefs.Replace(warning.WarningRef(), replacer)

		case "Citation":
			log.undefinedCites.Replace(warning.WarningRef(), replacer)

			/* Ignore as done via aux file
			case "Label":
				switch warning.WarningDef() {
				case "multiply defined":
					log.duplicatedLabels.Replace(warning.WarningRef(), replacer)
				}
			*/
		}
	}

	return task.StopTask
}

func (log *LogFile) warningBreakdown(consumer dataset.DataRowConsumer) {
	id := 0
	_ = log.warnings.ForEach(func(k string, warnings util.List[*Warning]) error {

		// Sort by page/file/line
		sort.SliceStable(warnings, func(i, j int) bool {
			wa, wb := warnings[i], warnings[j]
			return util.SortStringsInsensitive(
				[]string{
					util.SortableInt(wa.PageNo()),
					wa.File().RelFileName(),
					util.SortableInt(wa.LineNo()),
				},
				[]string{
					util.SortableInt(wb.PageNo()),
					wb.File().RelFileName(),
					util.SortableInt(wb.LineNo()),
				},
				0, 3)
		})

		// merge lines, done here as the warning col needs to be preserved
		i := 0
		for i < len(warnings)-1 {
			a, b := warnings[i], warnings[i+1]
			if a.PageNo() == b.PageNo() &&
				a.File().RelFileName() == b.File().RelFileName() {
				switch {
				// first entry is blank so just take the next entries value
				case a.lineNo == "":
					a.lineNo = b.lineNo

					// Strip duplicate number
				case a.origLineNo == b.origLineNo:

				// Merge the two line numbers
				default:
					// Join the two line numbers
					a.lineNo = util.JoinNonBlank(", ", a.lineNo, b.lineNo)
				}

				// Use b's origLineNo for the next comparison.
				a.origLineNo = b.origLineNo

				// Delete the second entry
				warnings = slices.Delete(warnings, i+1, i+2)
			} else {
				// Keep the second entry and move forward using it as the next first
				i++
			}
		}

		id = id + 1
		idS := fmt.Sprintf("%04d", id)

		msg := strings.ReplaceAll(k, "\n", "<br>")
		/*
			var msg util.List[string]
			msg = util.WordWrap(75, strings.Split(k, "\n")...)
		*/

		var warn util.List[*Warning]
		warn.AddAll(warnings, nil)

		for !warn.IsEmpty() {
			page, file, line := "", "", ""
			if w := warn.RemoveFirst(); w != nil {
				page, file, line = w.PageNo(), w.File().RelFileName(), w.LineNo()
			}

			consumer(idS, msg, page, file, line)
			msg = ""
		}

		return nil
	})
}
