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

</style>
<title>{{.Get "title"}}</title>
</head><body>
<h1>{{.Get "title"}}</h1>
{{ includeTemplate (.Get "frontMatter") . }}
{{ range $s := .Sections -}}
	{{ template "section" $s }}
{{- end }}
{{ includeTemplate (.Get "backMatter") . }}
</body></html>
`

	sectionTemplate = `
<a name="{{.Id}}"></a><h1>{{.Title}}</h1>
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
