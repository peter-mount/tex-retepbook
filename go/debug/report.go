package debug

import (
	"flag"
	"github.com/peter-mount/retep/go/util"
	"os"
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
		Append("File name", util.StripCWD(log.LogFileName)).
		AppendN("Size", int(fi.Size())).
		AppendN("Lines", log.logLineCount).
		End().
		// Report sections
		CounterSection("Files written to", "File", log.outputFiles).
		CounterSection("LaTeX Counters", "Counter", log.counters).
		CounterSection("File extensions used", "Extension", log.fileExtensions).
		//AlternateSection("Package Use", log.reportPackages).
		AlternateSection("Files read", log.reportFiles).
		AlternateSection("Reported Errors", log.reportErrors).
		//
		WriteToFile(*reportFlag)
}
