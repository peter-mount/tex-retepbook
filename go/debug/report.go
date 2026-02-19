package debug

import (
	"flag"
	"github.com/peter-mount/retep/go/util"
	"sort"
)

var (
	reportFlag = flag.String("o", "", "Write report to file")
)

func (log *LogFile) Report() error {
	if *reportFlag == "" {
		return nil
	}

	w, err := util.NewWriter(*reportFlag)
	if err != nil {
		return err
	}
	defer w.Close()

	w.Writef("Log file: %s", log.LogFileName)
	w.Writef(intFormat, "Lines", log.lineNo)

	log.reportCounters(w)
	log.reportPackages(w)

	w.Writeln()

	return w.Error()
}

func (log *LogFile) reportCounters(w *util.Writer) {
	reportCounter("Counter", log.Counters, w)
	reportCounter("File Extension", log.FileExtensions, w)
}

func reportCounter(label string, c util.Counter, w *util.Writer) {
	first := false
	_ = c.ForEach(func(s string, i int) error {
		if !first {
			first = true
			w.Writeln()
			w.Writef(stringFormat, label, "Count")
		}

		w.Writef(intFormat, s, i)
		return nil
	})
}

func (log *LogFile) reportPackages(w *util.Writer) {
	var l []string
	for k, c := range log.packages {
		if len(c) > 0 {
			l = append(l, k)
		}
	}

	if len(l) > 0 {
		sort.SliceStable(l, func(i, j int) bool {
			return l[i] < l[j]
		})

		w.Writeln()
		w.Writef(headingFormat, "Packages used more than once")
		w.Writef(stringFormat, "Package", "Usage Lines")

		for _, k := range l {
			lines := log.packages[k]
			numLines := len(lines)
			if numLines > 1 {
				w.Writef(intVarFormat, k, numLines, lines)
			}
		}
	}
}
