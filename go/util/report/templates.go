package report

import (
	"bytes"
	"html/template"
)

const (
	reportTemplate = `<html><head>
<style>
table {
	border: 1pt solid black;
	font-size: 80%;
}
tr:hover { background: #ccc; }
tr.sep td {
	border-top: 1pt solid black;
}
th {
	border-bottom: 1pt solid black;
}
td,th {
	vertical-align: top;
}
td.left { text-align:left; }
td.right {
	text-align: right;
	font-family: mono;
}

body {
	margin: 0;
	padding: 0;
	overflow: hidden;
}

.navOuter {
	position: absolute;
	top: 0;
	left: 0;
	bottom: 0;
	right: 0;
	margin: 0;
	padding: 0;
	overflow: hidden;
}

.navInner {
	position: absolute;
	top: 0;
	left: 0;
	bottom: 0;
	width: 12em;
	border-right: 1px solid black;
	padding-left: 0.2em;
	padding-right: 0.2em;
	overflow-y: auto;
	font-size: 80%;
}

.navInner h1 { font-size: 130%; }
.navInner h2 { font-size: 100%; }
.navInner h3 { font-size: 100%; }

.navInner a {
	display: block;
	color: blue;
}

.navInner a:visited { color: blue; }
.navInner a:hover {	background: #0cc; }

.navBody {
	position: absolute;
	top: 0;
	left: 10em;
	right: 0;
	bottom: 0;
	padding-left: 0.5em;
	overflow-y: scroll;
	padding-bottom: 0.5em;
}

</style>
<title>{{.Get "title"}}</title>
</head><body>
<div class="navOuter">
	<div class="navInner">
		<h1>{{.Get "title"}}</h1>
		<a href="#top">Top</a>
		{{ range $s := .Sections -}}
			{{ if eq $s.Class "group" -}}
				<h2>{{$s.Title}}</h2> 
			{{- else -}}
				<a href="#{{$s.Id}}">{{$s.Title}}</a>
			{{- end }}
		{{- end }}
	</div>
	<div class="navBody">
		<a name="top"></a>
		<h1>{{.Get "title"}}</h1>
		{{ includeTemplate (.Get "frontMatter") . }}
		{{ range $s := .Sections -}}
			{{ includeTemplate $s.Class $s }}
		{{- end }}
		{{ includeTemplate (.Get "backMatter") . }}
	</div>
</div>
</body></html>
`

	groupTemplate = `<a name="{{.Id}}"></a><h2>{{.Title}}</h2>`

	sectionTemplate = `
<a name="{{.Id}}"></a><h3>{{.Title}}</h3>
<table cellspacing="0">
<tr>
{{- range $h:=.Headers }}<th>{{$h}}</th>{{ end -}}
</tr>
{{ range $r:=.Lines }}{{ template "row" $r }}{{ end }}
</table>
`

	rowTemplate = `{{ $r := . }}<tr class="{{.Class}}">
{{- range $i,$c:=.Columns }}<td class="{{$r.CellClass $i}}">{{$c}}</td>{{ end -}}
</tr>
`
)

var (
	rootTemplate *template.Template
)

func init() {
	rootTemplate = template.
		New("").
		Funcs(map[string]any{
			"includeTemplate": includeTemplate,
		})
	err := NewTemplate("report", reportTemplate)

	if err == nil {
		err = NewTemplate("group", groupTemplate)
	}

	if err == nil {
		err = NewTemplate("section", sectionTemplate)
	}

	if err == nil {
		err = NewTemplate("row", rowTemplate)
	}

	if err == nil {
		err = NewTemplate("blank", "")
	}

	if err != nil {
		panic(err)
	}
}

func NewTemplate(name, text string) error {
	_, err := rootTemplate.New(name).Parse(text)
	return err
}

func includeTemplate(name string, data any) (template.HTML, error) {
	var buf bytes.Buffer
	if err := rootTemplate.ExecuteTemplate(&buf, name, data); err != nil {
		return "", err
	}
	return template.HTML(buf.String()), nil
}
