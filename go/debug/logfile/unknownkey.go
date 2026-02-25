package logfile

import (
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"github.com/peter-mount/retep/go/util/regex"
	"sort"
	"strings"
)

var (
	pUnknownKeyName int
	unknownKeyRegex = regex.New().
		//
		Append("pgfkeys Error: I do not know the key '").
		Group(&pUnknownKeyName).
		//Append(`[a-zA-Z0-9/@ ]+`).
		Append(`[^']+`).
		End().
		//Append("'").
		MustCompile()
)

func (log *LogFile) provideUnknownKey(p dataset.DataRowConsumer) {
	var results util.StringMap[util.List[*Error]]

	_ = log.errors.ForEach(func(k string, l util.List[*Error]) error {
		for _, e := range l {
			ex := strings.Join(e.explanation, "")

			if match := unknownKeyRegex.FindStringSubmatch(ex); match != nil {
				results.Replace(match[pUnknownKeyName], func(k string, u util.List[*Error]) util.List[*Error] {
					u.Add(e)
					return u
				})
			}
		}

		return nil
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
