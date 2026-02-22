package report

import (
	"context"
	"github.com/peter-mount/retep/go/debug/auxfile"
	"github.com/peter-mount/retep/go/debug/logfile"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"os"
	"path/filepath"
)

func GenerateReport(ctx context.Context) error {
	global := state2.GetGlobalState(ctx)
	state := state2.GetState(ctx)
	log := logfile.GetLogFile(ctx)

	rep := NewReport().
		Put("title", "TeX Debug").
		Put("frontMatter", "debugHeader").
		Put("nav", "debugNav").
		Put("body", "debugBody").
		Put("backMatter", "blank")

	destFile := ReportFile
	if destFile == "" {
		destFile = util.ReplaceExt(log.LogFileName, ".html")
	}

	if p, err := filepath.Abs(destFile); err != nil {
		return err
	} else {
		destFile = p
	}

	// Ensure the log file has its line counter set
	logFile := global.GetFile(log.LogFileName)
	logFile.SetLines(log.GetLineNo())
	log.Stats().Set(logFileSize, logFile.Size())

	// Tally the number of files written
	log.Stats().Set(filesWritten, log.OutputFiles().Size())

	var logFiles util.List[string]
	logFiles.AddAll(state.Args, func(s string) string {
		if filepath.Ext(s) == ".log" {
			return s
		}
		return ""
	})

	cwd, _ := os.Getwd()
	destPath := filepath.Dir(destFile)
	if p, err := filepath.Rel(cwd, filepath.Dir(destFile)); err != nil {
		return err
	} else {
		destPath = p
	}

	var reports util.StringMap[string]
	if err := logFiles.ForEach(func(s string) error {
		p, err := filepath.Rel(destPath, s)
		if err == nil {
			reports.Put(filepath.Base(p), util.ReplaceExt(p, ".html"))
		}
		return err
	}); err != nil {
		return err
	}

	rep.Put("log", log).
		Put("state", state).
		Put("aux", log.Aux).
		Put("logfile", util.StripCWD(log.LogFileName)).
		Put("stats", log.Stats()).
		Put("logFiles", logFiles).
		Put("reports", reports.Values()).
		//
		// References
		Put("duplicatedLabels", util.NewDataSet(log.Aux.DuplicatedLabels(),
			"stringMultiRow",
			"Duplicated Labels",
			auxfile.DuplicatedLabelsColumns...)).
		Put("undefinedRefs", util.NewDataSet(log.UndefinedRefs(),
			"seqMapList",
			"Undefined References",
			"Reference", "Location")).
		Put("undefinedCites", util.NewDataSet(log.UndefinedCites(),
			"seqMapList",
			"Undefined Citations",
			"Citation", "Location")).
		// errors/warnings
		Put("errors", util.NewDataSet(log.ReportErrorBreakdown(),
			"stringMultiRow",
			"Errors",
			"Error", "Location")).
		Put("warnings", util.NewDataSet(log.ReportWarnings(),
			"stringMultiRow",
			"Warnings",
			"Warning", "Page", "Location")).
		// Statistics
		Put("counters", log.Counters().DataSet("Counters", "Counter", "Count"))

	return global.CreateFile(destFile, rep.Execute)
	/*
			Group("Errors/Warnings").
			AlternateSection("Error breakdown", log.reportErrorBreakdown).
			AlternateSection("Reported Errors", log.reportErrors).
			AlternateSection("Reported Warnings", log.reportWarnings).
			//
			Group("Statistics").
			// Stats now in nav bar
			//CounterSection("Statistics", "Stat", log.stats, report.CounterNone).
			CounterSection("LaTeX Counters", "Counter", log.counters, report.CounterCount|report.CounterTotal).
			//
			//
			Group("Files").
			CounterSection("File extensions", "Extension", log.fileExtensions, report.CounterCount|report.CounterTotal).
			AlternateSection("Files read", log.reportFiles).
			CounterSection("Files written", "File", log.outputFiles, report.CounterCount)

		//AlternateSection("Package Use", log.reportPackages).

		if util.IsVerbose() {
			fmt.Printf("Generating %s\n", destFile)
		}
		return r.WriteToFile(destFile)
	*/
}
