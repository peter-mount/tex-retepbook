package report

func init() {

	NewTemplate("report", `<!DOCTYPE html>
<html><head>
{{ template "styles" . }}
<title>{{.title}}</title>
</head><body>
<div class="navOuter">
	<div class="navSide">
		<h1>{{.title}}</h1>
		<div class="navInner">
			<a href="#top">Top</a>
			{{ template "nav" . }}
		</div>
	</div>
	<div class="navTop">
		<h1>{{.title}}</h1>
	</div>
	<div class="navBody">
		<a name="top"></a>
		{{ template "body" . }}
	</div>
</div>
</body></html>
`)

	NewTemplate("nav", `
<h2>Undefined References</h2>
{{template "navDataset" .duplicatedLabels}}
{{template "navDataset" .undefinedRefs}}
{{template "navDataset" .undefinedCites}}

<h2>Errors/Warnings</h2>
{{template "navDataset" .errors}}
{{template "navDataset" .warnings}}

<h2>Statistics</h2>
{{template "navDataset" .counters}}

{{template "navAux" .}}
{{template "navIdx" .}}

<h2>Files</h2>
<a href="#{{genid "filesAux"}}">Aux Files</a>
{{template "navLogFileList" .}}

<h2>Reports</h2>
{{ range $v := .reports -}}
<a href="{{$v.Value}}">{{$v.Key}}</a>
{{- end }}

<h3></h3>
<table class="counter">
	<thead>
		<tr><th>Statistic</th><th>Count</th></th>
	</thead>
	<tbody>
		{{ range $k, $v := .stats -}}
			<tr><td>{{$k}}</td><td class="right">{{$v}}</td></tr>
		{{- end }}
	</tbody>
</table>

`)

	NewTemplate("body", `
{{ $root := . }}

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

{{template "auxBody" $root}}
{{template "idxBody" $root}}

<h2>Files</h2>

{{ template "auxFileTable" . }}
{{template "logFileList" $root}}

`)

	// Shows the nav bar to link to a Dataset
	NewTemplate("navDataset", `<a href="#{{.Id}}">{{.Title}}</a>`)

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

<a name="{{genid "filesAux"}}"></a>
<h3>Aux Files</h3>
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
		{{- range .auxFiles -}}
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
