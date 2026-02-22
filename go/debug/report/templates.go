package report

import "github.com/peter-mount/retep/go/util/report"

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
{{ template "auxFileTable" . }}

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
				<td class="right">{{.Page}}</td>
				<td>{{.Title}}</td>
			</tr>
		{{- end }}
	</tbody>
</table>
`)

	report.NewTemplate("auxFileTable", `
<table>
	<thead>
		<tr><th>Aux File</th><th>Lines</th><th>Bytes</th><th>Timestamp</th></tr>
	</thead>
	<tbody>
		{{- range .auxFiles -}}
			<tr>
				<td>{{.FileName}}</td>
				<td class="right">{{if ne .Lines 0}}{{.Lines}}{{end}}</td>
				<td class="right">{{.Size}}</td>
				<td>{{.ModTime|timestamp}}</td>
			</tr>
		{{- end -}}
	</tbody>
</table>
`)

}
