package idxfile

import "github.com/peter-mount/retep/go/debug/report"

func init() {
	report.NewTemplate("navIdx", `
{{ $root := . }}
<h2>Indices</h2>
{{ $indices := .idx.Indices }}
{{ range $k := $indices.OrderedKeys -}}
{{ $f := ($indices.Get $k) -}}
	<h3>{{$f.Name}}</h3>
	{{- range $g := (index $root "indices" $f.Name) -}}
		{{- $h := (index $g 0).Seq -}}
		<a class="index" href="#{{join "-" $f.Id $h}}">{{$h}}</a>
	{{- end -}}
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
		{{ range $gi, $g := (index $root "indices" $f.Name) -}}
			{{ if ge $gi 0 -}}
				<tr class="indexGroup{{ if ge $gi 1}} indexGroupNotFirst{{end}}">
					<th><a name="{{ join "-" $f.Id (index $g 0).Seq }}"></a>{{(index $g 0).Group}}</th>
					<th colspan="4"></th>
				</tr>
				<tr class="indexHead"><th>Item</th><th class="pageType">Page</th><th class="referenceType">Reference</th></tr>
			{{ end -}}
			{{ range $r := $g -}}
				<tr>
					{{- range $i, $c := $r.Row -}}
						{{- $class := index $r.Class $i -}}
						{{- if eq $i 0 }}<td>{{ end -}}
						{{- if lt $i 3 -}}
							{{- if ne $c "" }}<div class="indent{{$i}}{{if ne $class ""}} {{$class}}{{end}}">{{ expandTex $c }}</div>{{ end -}}
						{{- else -}}
							<td{{if ne $class ""}} class="{{$class}}"{{end}}>
								{{- expandTex $c -}}
							</td>
						{{- end -}}
						{{- if eq $i 2 }}</td>{{ end -}}
					{{- end -}}
				</tr>
			{{end -}}
		{{end -}}
	</tbody>
</table>

{{end}}
`)
}
