package report

import (
	"github.com/peter-mount/retep/go/util"
	"html/template"
)

var (
	rootTemplate *template.Template
)

func NewTemplate(name, text string) {
	if rootTemplate == nil {
		rootTemplate = template.
			New("").
			Funcs(map[string]any{
				"includeTemplate": includeTemplate,
				"timestamp":       timestamp,
				"genid":           util.GenRef,
			})
	}
	_, err := rootTemplate.New(name).Parse(text)
	if err != nil {
		panic(err)
	}
}
