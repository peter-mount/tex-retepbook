package report

import (
	"bytes"
	"html/template"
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
