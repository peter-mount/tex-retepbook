package report

func init() {
	NewTemplate("styles", `
<style>
body {
	margin: 0;
	padding: 0;
	overflow: hidden;
}

{{/* Global table styles */ -}}
table {
	border-top: 1pt solid black;
	border-bottom: 1pt solid black;
	border-spacing: 0px;
	font-size: 80%;
}

table tr td:first-child, table tr th:first-child { border-left: 1px solid black; }
table tr td:last-child, table tr th:last-child { border-right: 1px solid black; }

{{/* Headers have same background as h1, h2 etc. Last row has border on bottom */ -}}
thead tr { background: #ddd; }
thead tr:last-child th { border-bottom: 1pt solid black; }

{{/* Highlight when hovering over table body rows */ -}}
tbody tr:hover { background: #ccc; }

{{/* Section separating border, but not if it's the first row of the body */ -}}
tbody tr.sep:not(:first-child) td { border-top: 1pt solid black; }

{{/* All td and th cells are aligned to the top with some side padding */ -}}
td,th {
	vertical-align: top;
	padding-left: 0.25em;
	padding-right: 0.25em;
}

{{/* No border on last cell in row */ -}}
td:not(:last-child) { border-right: 1px solid black; }

{{/* Headers on both navbar and body */ -}}
h1, h2 {
	background: #ddd;
	border-top: 1px solid black;
	border-bottom: 1px solid black;
}

{{/* Layout the two main containers, navInner for the nav bar and navBody for the main content */ -}}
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
{{/* Navbar is 10em based on default font */ -}}
.navSide {
	position: absolute;
	top: 0;
	left: 0;
	bottom: 0;
	width: 10em;
	border-right: 1px solid black;
	overflow: hidden;
}
.navTop {
	position: absolute;
	top: 0;
	left: 10em;
	right: 0;
	z-index: 100;
}

.navSide h1, .navTop h1 { 
	font-size: 130%;
	margin-top: 0;
	border-top: 0;
	z-index: 100;
}
.navSide h1 { text-align: center; }
.navTop h1 {
	text-align: left;
	padding-left: 0.25em;
}

{{/* Main body takes up remaining space, left based on default font */ -}}
.navBody {
	position: absolute;
	top: 1.8em;
	left: 10em;
	right: 0;
	bottom: 0;
	overflow-y: scroll;
	margin-bottom: 0.2em;
	margin-left: 1px;
}
{{/* Nav bar content. This is inside navSide and separate as it's a smaller font-size, so 10em here is 8em (0.8*10) of default font size */ -}}
.navInner {
	position: absolute;
	top: 2.25em;
	bottom: 0;
	width: 100%;
	font-size: 80%;
	overflow-y: auto;
	padding-top: 0.2em;
}

{{/* Navbar specific styles for headers */ -}}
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
.navInner h3 { font-size: 100%; margin-bottom: 0.2em; }

{{/* a are blocks, fill the bar and highlight when hovered over */ -}}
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
.navInner a div { {{- /* The DataSet size */ -}}
	display: inline-block;
	position: absolute;
	right: 0.3em; {{- /* a.padding-right is 0.2 so with this makes right 0.5 matching a.padding-left */ -}}
	color: black;
}

{{/* Tables fill the bar and have no side borders */ -}}
.navInner table {
	width: 100%;
	border-left: 0;
	border-right: 0;
}
.navInner table th:first-child,
.navInner table td:first-child { padding-left: 0.5em; border-left: 0; }
.navInner table th:last-child,
.navInner table td:last-child{ padding-right: 0.5em; border-right: 0; }

{{/* Tables in main body are indented from side margins */ -}}
.navBody table {
	margin-left: 0.3em;
	margin-right: 0.3em;
}

{{/* Headers are indented slightly from left */ -}}
.navBody h1,.navBody h2,.navBody h3 {
	padding-left: 0.3em;
	margin-left: 0.2em;
	margin-right: 0.2em;
}
.navBody h1, .navBody h2 {
	border-left: 1px solid black;
	border-right: 1px solid black;
}

.navBody a, .navBody a:visited { color: blue; }
.navBody a:hover {	color: #88f; }

.navBody div.float {
	display: inline-block;
}

.navBody div.note {
	padding-left: 0.3em;
	margin-left: 0.2em;
	margin-right: 0.2em;
}
.navBody div.note div {
	font-size:80%;
}

{{/* Right align specific table columns

Template specific fields
*/ -}}
.auxFileTable > tbody > tr > td:nth-child(2),
.auxFileTable > tbody > tr > td:nth-child(3),
.counter > tbody > tr > td:nth-child(2),
.toc > tbody > tr > td:nth-child(3),

{{- /* Dataset classes */ -}}

.duplicatedLabels > tbody > tr > td:nth-child(4),
.warnings > tbody > tr > td:nth-child(2)
{ text-align:right; }

{{/* These tables fill the entire width of the page */ -}}
.controlSequence,
.duplicatedLabels,
.errors,
.undefinedRefs,
.undefinedCites,
.warnings { width: calc(100% - 0.6em); }

.fullWidth { width: calc(100% - 0.6em); }

{{/* Location fields */ -}}
.controlSequence tr td:nth-child(2),
.errors tr td:nth-child(2),
.undefinedRefs tr td:nth-child(2),
.undefinedCites tr td:nth-child(2),
.warnings tr td:nth-child(3) {
	max-width: 25em;
	width: 20em;
}

{{- /* Common field type widths, do not put formatting in here */ -}}
.fileTypeType	{ max-width: 5em; width: 5em; }
.locType		{ max-width: 25em; width: 20em; }
.pageType		{ width:3em; max-width:3em; }

table.controlSequence tr td:nth-child(3),
.indexPageType	{ width:10em; max-width:10em; }

.referenceType 	{ width:16em; max-width:20em; }
.sectionType	{ width:5em; max-width:5em; }
.sizeType		{ width:5em; max-width:5em; }
.timestampType 	{ width:16em; max-width:11em; }
.tocType 		{ width:8em; max-width:8em; }

table.controlSequence tr td:nth-child(3) { text-align: right; }

table.index { border-top: 0 }
table.index thead {display:none;}
table.index tr.indexGroup td:first-child, table.index tr.indexGroup th:first-child { border-left: 1px solid transparent; }
table.index tr.indexGroup td:last-child, table.index tr.indexGroup th:last-child { border-right: 1px solid transparent; }
table.index tr.indexGroup { background: transparent; }
table.index tr.indexGroup:hover { background: transparent; }
table.index tr.indexGroup th { font-size: 120%; text-align: left; }
table.index tr.indexGroupNotFirst th { border-top: 1px solid black; }
table.index tr.indexHead { background: #ddd; border-top: 1px solid black; border-bottom: 1px solid black; }
table.index tr.indexHead:hover { background: #ddd; }
table.index tr.indexHead th { border-top: 1px solid black; border-bottom: 1px solid black; }
table.index tr td:nth-child(2) { text-align: right; vertical-align: bottom; } 
table.index tr td:nth-child(3) { vertical-align: bottom; }

table.index tr td.sep, table.index tr div.sep { border-top: 1px solid black; }
table.index div.indent0 { margin-left:  0em; }
table.index div.indent1 { margin-left:  5em; }
table.index div.indent2 { margin-left: 10em; }
table.index tr td:first-child { {{- /* This ensures the div's inside the first cell align up when sep used */ -}}
	padding-top: 0;
	padding-right: 0;
	padding-left: 0;
}
table.index div{ padding-left: 0.25em } {{- /* 0.25em was originally in td but as we removed it we need it here */ -}}

a.index {
	display: inline-block;
	width: 11.5%;
	font-size: 80%;
	text-align: center;
}
</style>
`)

}
