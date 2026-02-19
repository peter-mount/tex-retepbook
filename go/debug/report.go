package debug

import (
	"flag"
	"fmt"
	"io"
	"sort"
)

var (
	noReportFlag = flag.Bool("noreport", false, "Do not show report")
)

func (log *LogFile) Report(w io.Writer) {
	if *noReportFlag {
		return
	}

	_, _ = fmt.Fprintf(w, stringFormat, "File", log.FileName)
	_, _ = fmt.Fprintf(w, intFormat, "Lines", log.lineNo)

	log.reportCounters(w)
	log.reportPackages(w)

	_, _ = fmt.Fprintln(w)
}

func (log *LogFile) reportCounters(w io.Writer) {
	var l []string
	for k, _ := range log.counters {
		l = append(l, k)
	}

	if len(l) > 0 {
		sort.SliceStable(l, func(i, j int) bool {
			return l[i] < l[j]
		})

		_, _ = fmt.Fprintln(w)
		_, _ = fmt.Fprintf(w, stringFormat, "Counter", "Value")

		for _, k := range l {
			_, _ = fmt.Fprintf(w, intFormat, k, log.counters[k])
		}
	}
}

func (log *LogFile) reportPackages(w io.Writer) {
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

		_, _ = fmt.Fprintln(w)
		_, _ = fmt.Fprintf(w, headingFormat, "Packages used more than once")
		_, _ = fmt.Fprintf(w, stringFormat, "Package", "Usage Lines")

		for _, k := range l {
			lines := log.packages[k]
			numLines := len(lines)
			if numLines > 1 {
				_, _ = fmt.Fprintf(w, intVarFormat, k, numLines, lines)
			}
		}
	}
}
