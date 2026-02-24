package logfile

import (
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"github.com/peter-mount/retep/go/util/regex"
	"sort"
	"strings"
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
	var results util.StringMap[util.List[*Error]]

	_ = log.errors.ForEach(func(k string, l util.List[*Error]) error {
		return l.ForEach(func(e *Error) error {
			if !strings.Contains(e.explanation[0], "Undefined control sequence") {
				return nil
			}
			for _, ex := range e.explanation {
				if match := undefCtrlSeqRegex.FindStringSubmatch(ex); match != nil {
					results.Replace(match[pUndefCtrlSeqMacro], func(k string, u util.List[*Error]) util.List[*Error] {
						u.Add(e)
						return u
					})
					break
				}
			}
			return nil
		})
	})

	_ = results.ForEachSortedKey(func(k string, l util.List[*Error]) error {
		sort.SliceStable(l, func(i, j int) bool {
			return l[i].file.FileName() < l[j].file.FileName() && l[i].lineNo < l[j].lineNo
		})

		for _, e := range l {
			p(k, e.file.RelFileName(), e.lineNo)
		}
		return nil
	})
}
