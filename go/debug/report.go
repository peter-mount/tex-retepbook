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
	err := report.NewTemplate("debugHeader", `
<table>
<tr><th>Log File</th><th>Lines</th><th>Bytes</th><th>Timestamp</th></tr>
<tr>
	<td>{{.Get "logfile"}}</td>
	<td class="right">{{(.Get "log").GetLineNo}}</td>
	<td class="right">{{(.Get "logfileInfo").Size}}</td>
	<td>{{(.Get "logfileInfo").ModTime|timestamp}}</td>
</tr>
</table>
`)

	if err == nil {
		err = report.NewTemplate("debugNav", `
<h3></h3>
<table>
<tr><th>Statistic</th><th>Count</th></th>
{{ range $k, $v := .Get "stats" -}}
<tr><td>{{$k}}</td><td class="right">{{$v}}</td></tr>
{{- end }}
</table>
`)
	}
	if err != nil {
		panic(err)
	}
}

func (log *LogFile) Report() error {
	if *reportFlag == "" {
		return nil
	}

	// Set the log file size in bytes
	fi, err := os.Stat(log.LogFileName)
	if err != nil {
		return err
	}

	log.stats.Set(logFileSize, int(fi.Size()))

	// Tally the number of files written
	log.stats.Set(filesWritten, log.outputFiles.Size())

	r := report.NewReport().
		//
		Set("title", "TeX Debug").
		// Use debugHeader template before the content
		Set("frontMatter", "debugHeader").
		Set("nav", "debugNav").
		//
		Set("log", log).
		Set("logfile", util.StripCWD(log.LogFileName)).
		Set("logfileInfo", fi).
		Set("stats", log.stats).
		// Report sections
		Group("Undefined References").
		AlternateSection("References", reportRefWarnings("Reference", log.undefinedRefs)).
		AlternateSection("Citations", reportRefWarnings("Citation", log.undefinedCites)).
		//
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

	return r.WriteToFile(*reportFlag)
}
