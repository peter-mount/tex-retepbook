package report

func init() {
	NewTemplate("styles", `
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
`)

}
