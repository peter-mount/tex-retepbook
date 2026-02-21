package debug

import (
	"flag"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/report"
	"os"
)

var (
	reportFlag = flag.String("o", "", "Write report to file")
)

func init() {
	err := report.NewTemplate("debugHeader", `Log file: {{.Get "logfile"}}`)

	if err != nil {
		panic(err)
	}
}

func (log *LogFile) Report() error {
	if *reportFlag == "" {
		return nil
	}

	// Set the log file size in bytes
	if fi, err := os.Stat(log.LogFileName); err != nil {
		return err
	} else {
		log.stats.Set(logFileSize, int(fi.Size()))
	}

	// Tally the number of files written
	log.stats.Set(filesWritten, log.outputFiles.Size())

	return report.NewReport().
		//
		Set("title", "TeX Debug").
		// Use debugHeader template before the content
		Set("frontMatter", "debugHeader").
		//
		Set("log", log).
		Set("logfile", util.StripCWD(log.LogFileName)).
		// Report sections
		CounterSection("Statistics", "Stat", log.stats, report.CounterNone).
		//
		AlternateSection("Undefined References", reportRefWarnings("Reference", log.undefinedRefs)).
		AlternateSection("Undefined Citations", reportRefWarnings("Citation", log.undefinedCites)).
		//
		AlternateSection("Error breakdown", log.reportErrorBreakdown).
		AlternateSection("Reported Errors", log.reportErrors).
		AlternateSection("Reported Warnings", log.reportWarnings).
		//
		CounterSection("LaTeX Counters", "Counter", log.counters, report.CounterCount|report.CounterTotal).
		CounterSection("Files written to", "File", log.outputFiles, report.CounterCount).
		CounterSection("File extensions used", "Extension", log.fileExtensions, report.CounterCount|report.CounterTotal).
		//AlternateSection("Package Use", log.reportPackages).
		//
		AlternateSection("Files read", log.reportFiles).
		//
		WriteToFile(*reportFlag)
}
