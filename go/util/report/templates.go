package report

import (
	"bytes"
	"html/template"
	"time"
)

const (
	reportTemplate = `<html><head>
<style>
table {
	border: 1pt solid black;
	border-spacing: 0px;
	font-size: 80%;
}

tr:first-child {
	background: #ddd;
	border-bottom: 1pt solid black;
}
tr:first-child:not(:last-child) th { border-bottom: 1pt solid black; }

tr:hover:not(:first-child) { background: #ccc; }

tr.sep td { border-top: 1pt solid black; }

td,th {
	vertical-align: top;
	padding-left: 0.25em;
	padding-right: 0.25em;
}
td:not(:last-child) { border-right: 1px solid black; }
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
h1,
h2 {
	background: #ddd;
	border-top: 1px solid black;
	border-bottom: 1px solid black;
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

.navSide {
	position: absolute;
	top: 0;
	left: 0;
	bottom: 0;
	width: 10em;
	border-right: 1px solid black;
}

.navBody {
	position: absolute;
	top: 0;
	left: 10em;
	right: 0;
	bottom: 0;
	overflow-y: scroll;
	margin-top: 0.5em;
	margin-bottom: 0.5em;
	margin-left: 1px;
}

.navInner {
	width: 100%;
	overflow-y: auto;
	font-size: 80%;
}

.navInner h1,
.navInner h2,
.navInner h3 {
	width: 100%;
	text-align: center;
	padding-left: 2px;
	padding-right: 2px;
	margin-left: 0;
	margin-right: 0;
}
.navInner h1 { font-size: 130%; }
.navInner h2 { font-size: 100%; }
.navInner h3 { font-size: 100%; }

.navInner a {
	width: 100%;
	display: block;
	color: blue;
	padding-left: 0.2em;
	padding-right: 0.2em;
}
.navInner a:visited { color: blue; }
.navInner a:hover {	background: #ccc; }

.navInner table {
	width: 100%;
	border-left: 0;
	border-right: 0;
}
.navInner table td:first-child { padding-left: 0.5em; }
.navInner table td:last-child { padding-right: 0.5em; }

.navBody table {
	margin-left: 0.3em;
	margin-right: 0.3em;
}

.navBody h1,
.navBody h2,
.navBody h3 {
	padding-left: 0.3em;
}

</style>
<title>{{.Get "title"}}</title>
</head><body>
<div class="navOuter">
	<div class="navSide">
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
			{{ includeTemplate (.Get "nav") . }}
		</div>
	</div>
	<div class="navBody">
		<a name="top"></a>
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
<table>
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
			"timestamp":       timestamp,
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

func timestamp(t time.Time) string {
	return t.Format("2006-01-02 15:04:05 Z07:00")
}
