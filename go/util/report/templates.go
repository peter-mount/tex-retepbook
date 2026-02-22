package report

import (
	"bytes"
	"github.com/peter-mount/retep/go/util"
	"html/template"
	"io"
	"time"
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
			"genid":           util.GenRef,
		})

	NewTemplate("report", `<!DOCTYPE html>
<html><head>
<style>
table {
	border: 1pt solid black;
	border-spacing: 0px;
	font-size: 80%;
}

thead tr { background: #ddd; }
thead tr:last-child th { border-bottom: 1pt solid black; }

tbody tr:hover { background: #ccc; }

tbody tr.sep:not(:first-child) td { border-top: 1pt solid black; }

td,th {
	vertical-align: top;
	padding-left: 0.25em;
	padding-right: 0.25em;
}
td:not(:last-child) { border-right: 1px solid black; }
td.left { text-align:left; }
td.right {
	text-align: right;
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
	overflow: hidden;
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
	position: relative;
	left:0;
	right:0;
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
	position: relative;
	left:0;
	right:0;
	display: block;
	color: blue;
	padding-left: 0.5em;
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
<title>{{.title}}</title>
</head><body>
<div class="navOuter">
	<div class="navSide">
		<div class="navInner">
			<h1>{{.title}}</h1>
			<a href="#top">Top</a>
			{{ includeTemplate .nav . }}
		</div>
	</div>
	<div class="navBody">
		<a name="top"></a>
		{{ includeTemplate .body . }}
	</div>
</div>
</body></html>
`)

	NewTemplate("blank", "")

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

	// Shows a Dataset[Counter]
	NewTemplate("counter", `
{{$c:=.}}
{{- range $k:= $c.Data.Keys}}
<tr><td class="left">{{$k}}</td><td class="right">{{$c.Data.Get $k}}</td></tr>
{{- end}}`)

	// Shows a Dataset[SequentialMap[string,List[string]]]
	NewTemplate("seqMapList", `
{{$c:=.}}
{{- range $k:= $c.Data.Keys}}
	{{- $l := $c.Data.Get $k }}
	{{- if eq 0 (len $l) }}
		<tr><td class="left">{{$k}}</td><td>Empty</td></tr>
	{{- else -}}
		{{ range $e := $l }}
			<tr><td>{{$k}}</td><td>{{.}}</td></tr>
			{{- $k = "" }}
		{{- end }}
	{{- end}}
{{- end}}`)

	// Shows a [][][]string where we have outer slice blocks, then inner slice of rows and columns
	NewTemplate("stringMultiRow", `
{{$c:=.}}
{{- range $block:= $c.Data}}
	{{- $class := "sep" }}
	{{- range $row := $block }}
		<tr class="{{$class}}">
		{{- range $row }}<td>{{.}}</td>{{end -}}
		</tr>{{ $class = "" -}}
	{{- end}}
{{- end}}`)

}

func NewTemplate(name, text string) {
	_, err := rootTemplate.New(name).Parse(text)
	if err != nil {
		panic(err)
	}
}

func ExecuteTemplate(w io.Writer, props any) error {
	return rootTemplate.ExecuteTemplate(w, "report", props)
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
