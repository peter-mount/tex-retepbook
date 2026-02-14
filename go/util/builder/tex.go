package builder

import (
	"github.com/peter-mount/retep/go/util"
)

func (t *tex) Caption(c string) Builder {
	if c != "" {
		t.Macro(util.Caption).Brace().Append(c).End()
	}
	return t
}

func (t *tex) Index() Builder {
	return t.append(util.Index)
}

func (t *tex) Label(c string) Builder {
	if c = util.LabelKey("", c); c != "" {
		t.Macro(util.Label).Brace().Append(c).End()
	}
	return t
}

func (t *tex) FootNote() Builder {
	return t.Macro(util.FootNote)
}

func (t *tex) SideNote() Builder {
	return t.Macro(util.SideNote)
}
