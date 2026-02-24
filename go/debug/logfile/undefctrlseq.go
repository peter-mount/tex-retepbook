package logfile

import (
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"github.com/peter-mount/retep/go/util/regex"
)

var (
	pUndefCtrlSeqMacro int
	undefCtrlSeqRegex  = regex.New().
				Group(&pUndefCtrlSeqMacro).
				Append(`\\[a-zA-Z@]+`).
				End().
				WhiteSpace().
				EndOfLine().
				MustCompile()
)

func (log *LogFile) provideUndefinedControlSequence(p dataset.DataRowConsumer) {
	_ = log.errors.ForEach(func(k string, l util.List[*Error]) error {
		return l.ForEach(func(e *Error) error {
			for _, ex := range e.explanation {
				if match := undefCtrlSeqRegex.FindStringSubmatch(ex); match != nil {
					p(match[pUndefCtrlSeqMacro], e.file.RelFileName(), e.lineNo)
					break
				}
			}
			return nil
		})
	})
}
