package report

const (
	pageTemplate = `<html><head>
<title>Report</title>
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
</head><body>`

	sectionTemplate = `
<a name=""></a><h1></h1>
<table cellspacing="0">
<tr><th></th></tr>
<tr><td class=""></td></tr>
</table>
`
)
