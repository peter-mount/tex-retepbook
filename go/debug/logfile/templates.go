package logfile

import "github.com/peter-mount/retep/go/debug/report"

func init() {
	report.NewTemplate("navLogFileList", `
<h2>Files</h2>
<a href="#{{genid "filesOpened"}}">Files Opened</a>
`)

	report.NewTemplate("logFileList", `
{{ $root := . }}
<a name="{{genid "filesOpened"}}"></a>
<h2>Files</h2>
<table class="fullWidth">
	<thead>
		<tr><th>File</th><th>Opens</th><th>Opened by</th></tr>
	</thead>
	<tbody>
		{{ range $f := $root.logFileList -}}
			<tr{{if $f.Sep}} class="sep"{{end}}><td>{{$f.File}}</td><td>{{$f.Opens}}</td><td>{{$f.Opened}}</td></tr>
		{{end -}}
	</tbody>
</table>
`)
}
