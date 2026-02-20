package debug

import (
	"flag"
	"github.com/peter-mount/retep/go/util"
	"os"
	"path/filepath"
)

var (
	reportFlag = flag.String("o", "", "Write report to file")
)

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

	w, err := util.NewWriter(*reportFlag)
	if err != nil {
		return err
	}
	defer w.Close()

	w.Writef("Log File: %s\n\n", util.StripCWD(log.LogFileName))

	r := util.NewReport()
	if filepath.Ext(*reportFlag) == ".html" {
		r.Html()
	}

	// Report sections
	r.CounterSection("Statistics", "Stat", log.stats, util.CounterNone).
		//
		AlternateSection("Undefined References", reportRefWarnings("Reference", log.undefinedRefs)).
		AlternateSection("Undefined Citations", reportRefWarnings("Citation", log.undefinedCites)).
		//
		AlternateSection("Error breakdown", log.reportErrorBreakdown).
		AlternateSection("Reported Errors", log.reportErrors).
		AlternateSection("Reported Warnings", log.reportWarnings).
		//
		CounterSection("LaTeX Counters", "Counter", log.counters, util.CounterCount|util.CounterTotal).
		CounterSection("Files written to", "File", log.outputFiles, util.CounterCount).
		CounterSection("File extensions used", "Extension", log.fileExtensions, util.CounterCount|util.CounterTotal).
		//AlternateSection("Package Use", log.reportPackages).
		//
		AlternateSection("Files read", log.reportFiles).
		//
		Write(w)

	return w.Error()
}
