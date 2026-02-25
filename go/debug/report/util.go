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
				"anchorFile":      anchorFile,
				"css":             func(s string) template.CSS { return template.CSS(s) },
				"expandTex":       expandTex,
				"genid":           util.GenRef,
				"includeTemplate": includeTemplate,
				"join":            util.Join,
				"linkFile":        linkFile,
				"linkFileLine":    linkFileLine,
				"sequence":        sequence,
				"timestamp":       timestamp,
			})
	}
	_, err := rootTemplate.New(name).Parse(text)
	if err != nil {
		panic(err)
	}
}
