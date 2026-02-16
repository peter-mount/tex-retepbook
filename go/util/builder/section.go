package builder

import (
	"github.com/peter-mount/retep/go/util"
	"strconv"
	"strings"
)

func (t *tex) NeedSpace(s string) Builder {
	s = strings.TrimSpace(s)

	// Integer then suffix with BaselineSkip
	if _, err := strconv.Atoi(s); err == nil {
		s = s + util.BaselineSkip
	}

	switch s {
	// These do not need this as they start a new page
	case util.Part, util.Chapter:
		return t

	// Sections require more space
	case util.Section, util.SubSection, util.SubSubSection:
		s = `15` + util.BaselineSkip

	// these need less space
	case util.Paragraph, util.SubParagraph, util.MiniSec:
		s = `10` + util.BaselineSkip
	}

	return t.Macro(util.NeedSpace).Brace().Macro(s).End()
}

func (t *tex) ClearPage() Builder {
	return t.Macro(util.ClearPage)
}

func (t *tex) section(name string) Builder {
	return t.NeedSpace(name).Macro(name).Brace()
}

func (t *tex) Part() Builder {
	return t.section(util.Part)
}

func (t *tex) Chapter() Builder {
	return t.section(util.Chapter)
}

func (t *tex) Section() Builder {
	return t.section(util.Section)
}

func (t *tex) SubSection() Builder {
	return t.section(util.SubSection)
}

func (t *tex) SubSubSection() Builder {
	return t.section(util.SubSubSection)
}

func (t *tex) Paragraph() Builder {
	return t.section(util.Paragraph)
}

func (t *tex) SubParagraph() Builder {
	return t.section(util.SubParagraph)
}

func (t *tex) MiniSec() Builder {
	return t.section(util.MiniSec)
}
