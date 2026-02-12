package builder

import "strings"

const (
	// Margin special case for table pos, indicates we want a margin table
	Margin = "margin"
	// Wide special case for table pos, indicates we want a wide table
	Wide = "wide"
)

func (t *tex) Figure(pos, caption, label string) Builder {
	return t.table("figure", pos, caption, label)
}

func (t *tex) FigureStar(pos, caption, label string) Builder {
	return t.table("figure*", pos, caption, label)
}

func (t *tex) Table(pos, caption, label string) Builder {
	return t.table("table", pos, caption, label)
}

func (t *tex) table(env, pos, caption, label string) Builder {
	switch pos {
	case Margin:
		pos = "ht"
	case Wide:
		pos = "h!"
	}

	t.Begin(env)
	if pos != "" {
		t.Square().Macro(pos).End()
	}

	t.Caption(caption).
		Label(label).
		NL()

	return t
}

func (t *tex) Tabular(pos TabularPos, colDef ColDefBuilder) Builder {
	return t.tabular("tabular", "", pos, colDef)
}

func (t *tex) TabularStar(width string, pos TabularPos, colDef ColDefBuilder) Builder {
	return t.tabular("tabular*", width, pos, colDef)
}

func (t *tex) tabular(env, width string, pos TabularPos, colDef ColDefBuilder) Builder {
	if colDef == nil {
		panic("ColDefBuilder is mandatory")
	}

	t.Begin(env)

	if width != "" {
		t.Brace().Macro(width).End()
	}

	switch pos {
	case TabularPosTop:
		t.Square().Append("t").End()
	case TabularPosBottom:
		t.Square().Append("b").End()
	default:
		// Ignore the parameter
	}

	t.Brace().Macro(colDef.Build()).End()

	return t.NL()
}

func (t *tex) TopRule() Builder {
	return t.append(`\toprule`)
}

func (t *tex) MidRule() Builder {
	return t.append(`\midrule`)
}

func (t *tex) BottomRule() Builder {
	return t.append(`\bottomrule`)
}

func (t *tex) TabCellBreak() Builder {
	return t.append(` & `)
}

func (t *tex) TabRowEnd() Builder {
	return t.append(` \\ `)
}

type TabularPos uint8

const (
	TabularPosDefault = iota
	TabularPosTop
	TabularPosBottom
)

type ColDefBuilder interface {
	Center() ColDefBuilder
	Left() ColDefBuilder
	P(string) ColDefBuilder
	Right() ColDefBuilder
	Rule() ColDefBuilder
	Sep(string) ColDefBuilder
	SepFill() ColDefBuilder

	Build() string
}

// ColDef provides a builder that builds the column definitions for a tabular
func ColDef() ColDefBuilder {
	return &colDef{}
}

type colDef struct {
	s []string
}

func (c *colDef) Build() string {
	return strings.Join(c.s, "")
}

func (c *colDef) append(s ...string) ColDefBuilder {
	c.s = append(c.s, s...)
	return c
}

func (c *colDef) Left() ColDefBuilder {
	return c.append("l")
}

func (c *colDef) Center() ColDefBuilder {
	return c.append("c")
}

func (c *colDef) Right() ColDefBuilder {
	return c.append("r")
}

func (c *colDef) P(s string) ColDefBuilder {
	return c.append("p{", s, "}")
}

func (c *colDef) Rule() ColDefBuilder {
	return c.append("|")
}

func (c *colDef) Sep(s string) ColDefBuilder {
	return c.append("@{", s, "}")
}

func (c *colDef) SepFill() ColDefBuilder {
	return c.Sep(`\extracolsep{\fill}`)
}
