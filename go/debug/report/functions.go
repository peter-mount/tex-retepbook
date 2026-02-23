package report

import (
	"bytes"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"html"
	"html/template"
	"strings"
	"time"
)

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

func expandTex(s string) template.HTML {
	for _, e := range expandTexStates {
		s = strings.ReplaceAll(s, e[0], e[1])
	}
	return template.HTML(s)
}

var expandTexStates = [][]string{
	{`\\`, `<br/>`},           // \\ to line break, It's o.k. as we don't use tables here
	{`\textbackslash `, `\`},  // Unescape \
	{`\textbackslash{}`, `\`}, // Unescape \
	{`\ignorespaces `, ``},    // Internal to tocs
	{`\ `, ` `},               // Forced space
	{`~`, ` `},                // Hard space
	{`\{`, `{`},               // {
	{`\}`, `}`},               // }
}

func idFile(s string) (string, string, string) {
	a := strings.SplitN(s, ":", 2)
	fileName := a[0]
	lineNo := ""
	if len(a) > 1 {
		lineNo = a[1]
		// Strip : if nothing after it
		if lineNo != "" {
			lineNo = ":" + lineNo
		}
	}
	return util.GenRef(fileName), fileName, lineNo
}

func isFile(s string) bool {
	switch {
	case len(s) < 2:
		return false
	case s[0] == '/',
		s[0] == '.' && s[1] == '/':
		return true
	default:
		return false
	}
}

func linkFile(s string) template.HTML {
	if !isFile(s) {
		return template.HTML(template.HTMLEscapeString(s))
	}

	id, fileName, lineNo := idFile(s)
	return template.HTML(
		fmt.Sprintf("<a href=\"#%s\">%s</a>%s",
			id,
			html.EscapeString(fileName),
			html.EscapeString(lineNo)),
	)
}

func linkFileLine(s string) template.HTML {
	if strings.Contains(s, ":") {
		return linkFile(s)
	}
	return template.HTML(template.HTMLEscapeString(s))
}

func anchorFile(s string) template.HTML {
	if !isFile(s) {
		return template.HTML(template.HTMLEscapeString(s))
	}

	id, _, _ := idFile(s)
	return template.HTML(
		fmt.Sprintf("<a name=\"%s\"></a>", id))
}
