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

func (t *tex) SectionType(name string) Builder {
	if name != "" && name[0] != '\\' {
		name = `\` + name
	}
	return t.NeedSpace(name).Macro(name).Brace()
}

func (t *tex) Part() Builder {
	return t.SectionType(util.Part)
}

func (t *tex) Chapter() Builder {
	return t.SectionType(util.Chapter)
}

func (t *tex) Section() Builder {
	return t.SectionType(util.Section)
}

func (t *tex) SubSection() Builder {
	return t.SectionType(util.SubSection)
}

func (t *tex) SubSubSection() Builder {
	return t.SectionType(util.SubSubSection)
}

func (t *tex) Paragraph() Builder {
	return t.SectionType(util.Paragraph)
}

func (t *tex) SubParagraph() Builder {
	return t.SectionType(util.SubParagraph)
}

func (t *tex) MiniSec() Builder {
	return t.SectionType(util.MiniSec)
}
