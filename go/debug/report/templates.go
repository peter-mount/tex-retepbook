package report

func init() {

	NewTemplate("report", `<!DOCTYPE html>
<html><head>
{{ template "styles" . }}
<title>{{.title}}</title>
</head><body>
<div class="navOuter">
	<div class="navSide">
		<h1>TeX Debug</h1>
		<div class="navInner">
			<a href="#top">Top</a>
			{{ template "nav" . }}
		</div>
	</div>
	<div class="navTop">
		<h1>{{.title}}<span>{{.logFileTimestamp}}</span></h1>
	</div>
	<div class="navBody">
		<a name="top"></a>
		{{ template "body" . }}
	</div>
</div>
</body></html>
`)

	NewTemplate("nav", `
<h2>Reference Issues</h2>
{{range .referenceIssues}}{{template "navDataset" .}}{{end}}

<h2>Errors/Warnings</h2>
{{range .errors}}{{template "navDataset" .}}{{end}}

<h2>Statistics</h2>
{{range .statistics}}{{template "navDataset" .}}{{end}}

{{template "navAux" .}}
{{template "navIdx" .}}

<h2>References</h2>
{{range .references}}{{template "navDataset" .}}{{end}}

<h2>Files</h2>
{{range .files}}{{template "navDataset" .}}{{end}}

`)

	NewTemplate("body", `
{{ $root := . }}

<h2>Reference Issues</h2>
{{range .referenceIssues}}{{template "dataset" .}}{{end}}

<h2>Errors/Warnings</h2>
{{range .errors}}{{template "dataset" .}}{{end}}

<h2>Statistics</h2>
{{- range .statistics -}}
	<div class="float">{{template "dataset" .}}</div>
{{- end -}}

{{template "auxBody" $root}}
{{template "idxBody" $root}}

<h2>References</h2>
{{range .references}}{{template "dataset" .}}{{end}}

<h2>Files</h2>
{{range .files}}{{template "dataset" .}}{{end}}

{{template "logFileList" $root}}

`)

	// Shows the nav bar to link to a Dataset
	NewTemplate("navDataset", `<a href="#{{.Id}}">{{.NavTitle}}{{if ge .Size 0}}<div>{{.Size}}</div>{{end}}</a>`)

	NewTemplate("dataset", `
<a name="{{$.Id}}"></a>
<h3>{{$.Title}}</h3>
<table{{ if ne $.Class ""}} class="{{$.Class}}"{{end}}>
	<thead>
		<tr>{{range $.Headers}}<th>{{.}}</th>{{end}}</tr>
	</thead>
	<tbody>
		{{- includeTemplate .Template . -}}
	</tbody>
</table>
`)

	// Shows a Dataset[SequentialMap[string,List[string]]]
	NewTemplate("seqMapList", `
{{ $c := . }}
{{ $f := 0 -}}
{{- range $k:= $c.Data.Keys}}
	{{- $l := $c.Data.Get $k }}
	{{ range $e := $l }}
		{{- $f = 1 }}
		<tr><td>{{$k}}</td><td>{{.}}</td></tr>
		{{- $k = "" }}
	{{- end }}
{{- end}}
{{- if eq 0 $f -}}
	<tr><td>No results</td><td></td></tr>
{{- end}}`)

	// based on seqMapList, value column is a file reference so linked
	NewTemplate("seqMapListLoc", `
{{ $c := . }}
{{ $f := 0 -}}
{{- range $k:= $c.Data.Keys}}
	{{- $l := $c.Data.Get $k }}
	{{ range $e := $l }}
		{{- $f = 1 }}
		<tr><td>{{$k}}</td><td>{{.|linkFile}}</td></tr>
		{{- $k = "" }}
	{{- end }}
{{- end}}
{{- if eq 0 $f -}}
	<tr><td>No results</td><td></td></tr>
{{- end}}`)

	// Shows a [][][]string where we have outer slice blocks, then inner slice of rows and columns
	NewTemplate("stringMultiRow", `
{{ $c := . -}}
{{ $f := 0 -}}
{{- range $block:= $c.Data}}
	{{- $class := "sep" }}
	{{- range $row := $block }}
		{{- $f = 1 }}
		<tr class="{{$class}}">
		{{- range $row }}<td>{{.}}</td>{{end -}}
		</tr>{{ $class = "" -}}
	{{- end}}
{{- end}}
{{- if eq 0 $f -}}
	<tr><td colspan="{{len $c.Headers}}">No results</td></tr>
{{- end}}`)
	// like stringMultiRow but value column is file reference so linked
	NewTemplate("stringMultiRowLoc", `
{{ $c := . -}}
{{ $f := 0 -}}
{{- range $block:= $c.Data}}
	{{- $class := "sep" }}
	{{- range $row := $block }}
		{{- $f = 1 }}
		<tr class="{{$class}}">
		{{- range $row }}<td>{{.|linkFileLine}}</td>{{end -}}
		</tr>{{ $class = "" -}}
	{{- end}}
{{- end}}
{{- if eq 0 $f -}}
	<tr><td colspan="{{len $c.Headers}}">No results</td></tr>
{{- end}}`)

	// Shows a Dataset[Counter]
	NewTemplate("counter", `
{{$c:=.}}
{{- range $k:= $c.Data.Keys}}
<tr><td>{{$k}}</td><td>{{$c.Data.Get $k}}</td></tr>
{{- end}}`)

	NewTemplate("auxFileTable", `

<a name="{{.Id}}"></a>
<h3>{{.Title}}</h3>
<table class="auxFileTable fullWidth">
	<thead>
		<tr>
			<th>Aux File</th>
			<th class="sizeType">Lines</th>
			<th class="sizeType">Bytes</th>
			<th class="timestampType">Timestamp</th>
			<th class="fileTypeType">File Type</th>
		</tr>
	</thead>
	<tbody>
		{{- range .Data -}}
			<tr>
				<td>{{.FileName}}</td>
				<td>{{if ne .Lines 0}}{{.Lines}}{{end}}</td>
				<td>{{.Size}}</td>
				<td>{{.ModTime|timestamp}}</td>
				<td>{{.FileType}}</td>
			</tr>
		{{- end -}}
	</tbody>
</table>
`)

}
