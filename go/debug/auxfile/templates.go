package auxfile

import "github.com/peter-mount/retep/go/debug/report"

func init() {
	report.NewTemplate("navAux", `
<h2>Table of Contents</h2>
{{ range .toc }}<a href="#{{.Id}}">{{.Title}}</a>{{end}}
`)

	report.NewTemplate("auxBody", `
{{ $root := . }}
<h2>Table of Contents</h2>
{{ range .toc -}}
{{template "dataset" .}}
{{/*
<a name="{{.Id}}"></a>
<h3>{{.Title}}</h3>
{{ includeTemplate .Template .Data -}}
*/}}
{{end}}
`)

	report.NewTemplate("toc", `
<table class="toc fullWidth">
	<thead>
		<tr>
			<th class="tocType">Type</th>
			<th class="sectionType">Section</th>
			<th class="pageType">Page</th>
			<th>Title</th>
		</tr>
	</thead>
	<tbody>
		{{- range $t := . }}
			<tr>
				<td>{{.Type}}</td>
				<td>{{.Section}}</td>
				<td>{{.Page}}</td>
				<td>{{expandTex .Title}}</td>
			</tr>
		{{- else}}
			<tr><td></td><td></td><td></td><td>No ToC</td></tr>
		{{- end }}
	</tbody>
</table>
`)

	report.NewTemplate("duplicatedLabels", `
{{$c:=.}}
{{- range $block:= $c.Data}}
	{{- $class := "sep" }}
	{{- range $row := $block }}
		<tr class="{{$class}}">
			{{- range $i, $c := $row -}}
				{{- if eq $i 3 -}}
					<td>{{.|expandTex}}</td>
				{{- else if eq $i 4 -}}
					<td>{{.|linkFileLine}}</td>
				{{- else -}}
					<td>{{.}}</td>
				{{- end -}}
			{{- end -}}
		</tr>{{ $class = "" -}}
	{{- end}}
{{- else}}
	<tr><td>No results</td>{{range sequence 1 (len $c.Headers)}}<td>&nbsp;</td>{{end}}</tr>
{{- end}}`)

}
