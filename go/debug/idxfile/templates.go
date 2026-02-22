package idxfile

import "github.com/peter-mount/retep/go/debug/report"

func init() {
	report.NewTemplate("navIdx", `
{{ $root := . }}
<h2>Indices</h2>
{{ $indices := .idx.Indices }}
{{ range $k := $indices.OrderedKeys -}}
{{ $f := ($indices.Get $k) -}}
<a href="#{{$f.Id}}">{{$f.Name}}</a>
{{end}}
`)

	report.NewTemplate("idxBody", `
{{ $root := . }}
<h2>Indices</h2>
{{ $indices := .idx.Indices }}
{{ range $k := $indices.OrderedKeys -}}
{{ $f := ($indices.Get $k) -}}
<a name="{{$f.Id}}"></a>
<h3>{{$f.Name}}</h3>
<table class="index fullWidth">
	<thead>
		<tr><th>Item</th><th>SubItem</th><th>SubSubItem</th><th class="pageType">Page</th><th class="referenceType">Reference</th></tr>
	</thead>
	<tbody>
		{{ range $r := (index $root "indices" $f.Name) -}}
			<tr>{{range $r.Row}}<td>{{.}}</td>{{end}}</tr>
		{{end -}}
	</tbody>
</table>

{{end}}
`)
}
