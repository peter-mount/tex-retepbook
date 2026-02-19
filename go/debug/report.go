package debug

import (
	"flag"
	"github.com/peter-mount/retep/go/util"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

var (
	reportFlag = flag.String("o", "", "Write report to file")
)

func (log *LogFile) Report() error {
	if *reportFlag == "" {
		return nil
	}

	fi, err := os.Stat(log.LogFileName)
	if err != nil {
		return err
	}

	return util.NewReport().
		// Logfile details
		Section("Log File").
		Append("File name", log.LogFileName).
		AppendN("Size", int(fi.Size())).
		AppendN("Lines", log.logLineCount).
		End().
		// Report sections
		CounterSection("LaTeX Counters", "Counter", log.Counters).
		CounterSection("File extensions used", "Extension", log.FileExtensions).
		AlternateSection("Package Use", log.reportPackages).
		//
		WriteToFile(*reportFlag)
}

func (log *LogFile) reportPackages(s util.ReportSection) {
	s.Headers("Package", "Usage", "Package") //, "", "", "", "")

	if len(log.packages) == 0 {
		return
	}

	// l = sorted package names
	var l []string
	for k, c := range log.packages {
		if len(c) > 0 {
			l = append(l, k)
		}
	}
	sort.SliceStable(l, func(i, j int) bool {
		return l[i] < l[j]
	})

	for _, k := range l {
		l = nil
		lines := log.packages[k]
		numLines := len(lines)
		v := strconv.Itoa(numLines)
		for i, e := range lines {
			l = append(l, filepath.Base(e.FileName))
			if (i % 5) == 0 {
				s.Append(k, v, l...)
				l = nil
				k, v = "", ""
			}
		}

		if len(l) > 0 {
			s.Append(k, v, l...)
		}
	}
}
