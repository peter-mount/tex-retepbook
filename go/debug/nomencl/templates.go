package nomencl

import "github.com/peter-mount/retep/go/debug/report"

func init() {

	report.NewTemplate("nomenclature", `
<div class="note">
	<div>
		Note: If nomenclature groups are in use, the first character of the sort key defines the group the entry is placed within.
	</div>
	<div>
		The "G" column shows this character.
	</div>
</div>
<table class="nomenclature fullWidth">
	<thead>
		<tr>
			<th>G</th>
			<th class="referenceType">Sort Key</th>
			<th class="referenceType">Legend</th>
			<th>Description</th>
		</tr>
	</thead>
	<tbody>
		{{- range $t := . }}
			<tr>
				<td>{{.Group}}</td>
				<td>{{.Sort}}</td>
				<td>{{.Key}}</td>
				<td>{{.Desc|expandTex}}</td>
			</tr>
		{{- end }}
	</tbody>
</table>
`)

}
