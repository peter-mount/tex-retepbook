package report

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"html"
	"html/template"
	"iter"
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

var (
	sequenceError = errors.New("sequence start [end [step]]")
)

// sequence returns a sequence counting between a range of numbers.
// start is required.
// end if not defined is set to start+1 so this returns a single digit.
// step if provided defines the step size between iterations. Defaults to 1
//
// This will return an error if:
// start is not provided,
// more than 3 integers provided,
// step is invalid, e.g. negative when start<end or positive when start>end
func sequence(pos ...int) (iter.Seq[int], error) {
	var start, end, step int
	switch len(pos) {
	case 1:
		start, end, step = pos[0], pos[0]+1, 1

	case 2:
		start, end, step = pos[0], pos[1], 1

	case 3:
		start, end, step = pos[0], pos[1], pos[2]

	default:
		return nil, sequenceError
	}

	switch {
	case start < end && step > 0:
		return func(yield func(int) bool) {
			for i := start; i < end; i = i + step {
				if !yield(i) {
					return
				}
			}
		}, nil

	case start > end && step < 0:
		return func(yield func(int) bool) {
			for i := start; i > end; i = i + step {
				if !yield(i) {
					return
				}
			}
		}, nil

	default:
		return nil, sequenceError
	}
}
