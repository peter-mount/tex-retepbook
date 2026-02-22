package logfile

import (
	"github.com/peter-mount/retep/go/debug/auxfile"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/report"
	"os"
	"path/filepath"
)

func init() {
	report.NewTemplate("debugNav", `
<h2>Undefined References</h2>
{{template "navDataset" .duplicatedLabels}}
{{template "navDataset" .undefinedRefs}}
{{template "navDataset" .undefinedCites}}

<h2>Errors/Warnings</h2>
{{template "navDataset" .errors}}
{{template "navDataset" .warnings}}

<h2>Statistics</h2>
{{template "navDataset" .counters}}

<h2>Table of Contents</h2>
{{ range .aux.Toc.OrderedKeys }}<a href="#{{.|genid}}">{{.}}</a>{{end}}

<h2>Files</h2>

<h3></h3>
<table>
	<thead>
		<tr><th>Statistic</th><th>Count</th></th>
	</thead>
	<tbody>
		{{ range $k, $v := .stats -}}
			<tr><td>{{$k}}</td><td class="right">{{$v}}</td></tr>
		{{- end }}
	</tbody>
</table>

<h2>Reports</h2>
{{ range $v := .reports -}}
<a href="{{$v.Value}}">{{$v.Key}}</a>
{{- end }}

`)

	report.NewTemplate("debugBody", `
{{ $root := . }}
{{ template "debugHeader" . }}

<h2>References</h2>
{{template "dataset" .duplicatedLabels}}
{{template "dataset" .undefinedRefs}}
{{template "dataset" .undefinedCites}}

<h2>Errors/Warnings</h2>
{{template "dataset" .errors}}
{{template "dataset" .warnings}}

<h2>Statistics</h2>

<h2>Statistics</h2>
{{template "dataset" .counters}}

<h2>Table of Contents</h2>
{{ range $k := .aux.Toc.Keys -}}
<a name="{{genid $k}}"></a>
<h3>{{$k}}</h3>
{{template "toc" ($root.aux.Toc.Get $k) -}}
{{end}}

<h2>Files</h2>

`)

	report.NewTemplate("toc", `
<table>
	<thead>
		<tr><th>Type</th><th>Section</th><th>Page</th><th>Title</th></tr>
	</thead>
	<tbody>
		{{- range $t := . }}
			<tr>
				<td>{{.Type}}</td>
				<td>{{.Section}}</td>
				<td>{{.Page}}</td>
				<td>{{.Title}}</td>
			</tr>
		{{- end }}
	</tbody>
</table>
`)

	report.NewTemplate("debugHeader", `
<table>
	<thead>
		<tr><th>Log File</th><th>Lines</th><th>Bytes</th><th>Timestamp</th></tr>
	</thead>
	<tbody>
		<tr>
			<td>{{.logfile}}</td>
			<td class="right">{{.log.GetLineNo}}</td>
			<td class="right">{{.logfileInfo.Size}}</td>
			<td>{{.logfileInfo.ModTime|timestamp}}</td>
		</tr>
	</tbody>
</table>
`)

}

var (
	ReportFile string
)

func (log *LogFile) Report() error {
	destFile := ReportFile
	if destFile == "" {
		destFile = util.ReplaceExt(log.LogFileName, ".html")
	}
	if p, err := filepath.Abs(destFile); err != nil {
		return err
	} else {
		destFile = p
	}

	// Set the log file size in bytes
	var fi os.FileInfo
	if p, err := os.Stat(log.LogFileName); err != nil {
		return err
	} else {
		fi = p
	}

	log.stats.Set(logFileSize, int(fi.Size()))

	// Tally the number of files written
	log.stats.Set(filesWritten, log.outputFiles.Size())

	state := log.State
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

	properties := map[string]any{
		"title": "TeX Debug",
		// Use debugHeader template before the content
		"frontMatter": "debugHeader",
		"nav":         "debugNav",
		"body":        "debugBody",
		"backMatter":  "blank",
		//
		"log":         log,
		"state":       state,
		"aux":         log.Aux,
		"logfile":     util.StripCWD(log.LogFileName),
		"logfileInfo": fi,
		"stats":       log.stats,
		"logFiles":    logFiles,
		"reports":     reports.Values(),
		//
		// References
		"duplicatedLabels": util.NewDataSet(log.Aux.DuplicatedLabels(),
			"stringMultiRow",
			"Duplicated Labels",
			auxfile.DuplicatedLabelsColumns...),
		"undefinedRefs": util.NewDataSet(log.undefinedRefs,
			"seqMapList",
			"Undefined References",
			"Reference", "Location"),
		"undefinedCites": util.NewDataSet(log.undefinedCites,
			"seqMapList",
			"Undefined Citations",
			"Citation", "Location"),
		// errors/warnings
		"errors": util.NewDataSet(log.reportErrorBreakdown(),
			"stringMultiRow",
			"Errors",
			"Error", "Location"),
		"warnings": util.NewDataSet(log.reportWarnings(),
			"stringMultiRow",
			"Warnings",
			"Warning", "Page", "Location"),
		// Statistics
		"counters": log.counters.DataSet("Counters", "Counter", "Count"),
	}

	f, err := os.Create(destFile)
	if err != nil {
		return err
	}
	defer f.Close()
	return report.ExecuteTemplate(f, properties)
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
