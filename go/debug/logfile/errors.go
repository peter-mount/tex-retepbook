package logfile

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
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

	if util.IsVerbose() {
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

func (log *LogFile) errorBreakdown(consumer dataset.DataRowConsumer) {
	var results util.SequentialMap[string, [][]string]
	_ = log.errors.ForEach(func(_ string, u util.List[*Error]) error {
		for _, e := range u {
			// Default with message then use the first non "" line in explanation
			ka := util.WordWrap(75, e.explanation...)
			if len(ka) > 0 {
				// Strip the leading ! on some errors
				key := ka[0]
				key = strings.TrimSpace(key)
				key = strings.TrimPrefix(key, "!")
				key = strings.TrimSpace(key)
				ka[0] = key
			}

			// Long key but it ensures we group related errors together
			key := strings.Join(ka, "\n")

			// Get the first file containing the error
			f := e.stack.GetFirst()
			if f == nil {
				f = e.file
			}

			results.Replace(key, func(_ string, k [][]string) [][]string {
				if FileNoSkip(f) {
					k = append(k, []string{f.RelFileName(), e.lineNo})
				}
				return k
			})
		}
		return nil
	})

	id := 0
	_ = results.ForEach(func(key string, e [][]string) error {
		id = id + 1
		idS := fmt.Sprintf("%04d", id)

		ka := strings.Split(key, "\n")

		for !(len(ka) == 0 && len(e) == 0) {
			k, f, l := "", "", ""
			if len(ka) > 0 {
				k = ka[0]
				ka = ka[1:]
			}
			if len(e) > 0 {
				f, l = e[0][0], e[0][1]
				e = e[1:]
			}
			consumer(idS, k, f, l)
		}
		return nil
	})
}

func (log *LogFile) reportErrorBreakdown() [][][]string {
	var results util.SequentialMap[string, *util.MultiKey]
	_ = log.errors.ForEach(func(_ string, u util.List[*Error]) error {
		return u.ForEach(func(e *Error) error {
			// Default with message then use the first non "" line in explanation
			ka := util.WordWrap(75, e.explanation...)
			if len(ka) > 0 {
				// Strip the leading ! on some errors
				key := ka[0]
				key = strings.TrimSpace(key)
				key = strings.TrimPrefix(key, "!")
				key = strings.TrimSpace(key)
				ka[0] = key
			}

			// Long key but it ensures we group related errors together
			key := strings.Join(ka, "\n")

			// Get the first file containing the error
			f := e.stack.GetFirst()
			if f == nil {
				f = e.file
			}

			results.Replace(key, func(_ string, k *util.MultiKey) *util.MultiKey {
				if FileNoSkip(f) {
					if k == nil {
						k = &util.MultiKey{Key: ka}
					}

					k.Value.AddIfNotPresent(util.Join(":", f.RelFileName(), e.lineNo))
				}
				return k
			})
			return nil
		})
	})

	var r [][][]string
	_ = results.ForEach(func(k string, v *util.MultiKey) error {
		r = append(r, v.Values())
		return nil
	})
	return r
}
