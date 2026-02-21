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

	r := report.NewReport().
		//
		Set("title", "TeX Debug").
		// Use debugHeader template before the content
		Set("frontMatter", "debugHeader").
		//
		Set("log", log).
		Set("logfile", util.StripCWD(log.LogFileName)).
		// Report sections
		Group("Statistics").
		CounterSection("Statistics", "Stat", log.stats, report.CounterNone).
		CounterSection("LaTeX Counters", "Counter", log.counters, report.CounterCount|report.CounterTotal).
		//
		Group("Undefined References").
		AlternateSection("References", reportRefWarnings("Reference", log.undefinedRefs)).
		AlternateSection("Citations", reportRefWarnings("Citation", log.undefinedCites)).
		//
		Group("Errors/Warnings").
		AlternateSection("Error breakdown", log.reportErrorBreakdown).
		AlternateSection("Reported Errors", log.reportErrors).
		AlternateSection("Reported Warnings", log.reportWarnings).
		//
		//
		Group("Files").
		CounterSection("File extensions", "Extension", log.fileExtensions, report.CounterCount|report.CounterTotal).
		AlternateSection("Files read", log.reportFiles).
		CounterSection("Files written", "File", log.outputFiles, report.CounterCount)

	//AlternateSection("Package Use", log.reportPackages).

	return r.WriteToFile(*reportFlag)
}
