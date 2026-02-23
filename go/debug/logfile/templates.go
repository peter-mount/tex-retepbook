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
			<tr{{if $f.Sep}} class="sep"{{end}}>
				<td>{{if ne $f.File ""}}<a name="{{genid $f.File}}"></a>{{$f.File}}{{end}}</td>
				<td>{{if ne $f.Opens ""}}<a href="#{{genid $f.Opens}}">{{$f.Opens}}</a>{{end}}</td>
				<td>{{if ne $f.Opened ""}}<a href="#{{genid $f.Opened}}">{{$f.Opened}}</a>{{end}}</td>
			</tr>
		{{end -}}
	</tbody>
</table>
`)
}
