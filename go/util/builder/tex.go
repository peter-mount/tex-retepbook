package builder

import (
	"strings"
)

func (t *tex) Caption(c string) Builder {
	if c != "" {
		t.append(`\caption{`, c, `}`)
	}
	return t
}

func (t *tex) Index() Builder {
	return t.append(`\index`)
}

func (t *tex) Label(c string) Builder {
	c = strings.ReplaceAll(c, `\`, "")
	c = strings.ReplaceAll(c, `@`, ":")
	c = strings.ReplaceAll(c, `!`, ":")
	c = strings.TrimSpace(c)
	if c != "" {
		t.append(`\label{`, c, `}`)
	}
	return t
}
