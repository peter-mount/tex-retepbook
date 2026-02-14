package builder

import (
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"strings"
)

func (t *tex) Figure(pos FloatPosBuilder, caption, label string) Builder {
	return t.table(util.Figure, pos, caption, label)
}

func (t *tex) FigureStar(pos FloatPosBuilder, caption, label string) Builder {
	return t.table(util.FigureStar, pos, caption, label)
}

func (t *tex) Table(pos FloatPosBuilder, caption, label string) Builder {
	return t.table(util.Table, pos, caption, label)
}

func (t *tex) TableStar(pos FloatPosBuilder, caption, label string) Builder {
	return t.table(util.TableStar, pos, caption, label)
}

func (t *tex) TableMargin(caption, label string) Builder {
	return t.Table(FloatPos().Margin(), caption, label)
}

func (t *tex) TableWide(caption, label string) Builder {
	return t.TableStar(FloatPos().Wide(), caption, label)
}

func (t *tex) LongTable(colDef ColDefBuilder, caption, label string) Builder {
	return t.longTable(util.LongTable, colDef, caption, label)
}

func (t *tex) TopicLongTable(colDef ColDefBuilder, caption, label string) Builder {
	return t.longTable(util.TopicLongTable, colDef, caption, label)
}

func (t *tex) Topic(s string) Builder {
	t.Macro(util.Topic)
	if s = strings.TrimSpace(s); s != "" {
		t.Square().Append(s).End()
	}
	return t
}

func (t *tex) TopicLine() Builder {
	return t.Macro(util.TopicLine)
}

func (t *tex) TopicSetContinuationCode() Builder {
	return t.Macro(util.TopicSetContinuationCode).Brace()
}

func (t *tex) longTable(env string, colDef ColDefBuilder, caption, label string) Builder {
	return t.
		Begin(env).
		Brace().Macro(colDef.Build()).End().
		Caption(caption).
		Label(label).
		NL()
}

func (t *tex) assetNotInLongTable() Builder {
	if t.inLongTable {
		panic("Cannot use this option inside a long table!")
	}
	return t
}
func (t *tex) table(env string, pos FloatPosBuilder, caption, label string) Builder {
	t.Begin(env)

	if reqPos := pos.Build(); reqPos != "" {
		t.Square().Macro(reqPos).End()
	}

	t.Caption(caption).
		Label(label).
		NL()

	return t
}

func (t *tex) Tabular(pos TabularPos, colDef ColDefBuilder) Builder {
	return t.tabular(util.Tabular, "", pos, colDef)
}

func (t *tex) TabularStar(width string, pos TabularPos, colDef ColDefBuilder) Builder {
	return t.tabular(util.TabularStar, width, pos, colDef)
}

func (t *tex) tabular(env, width string, pos TabularPos, colDef ColDefBuilder) Builder {
	t.Begin(env)

	if width != "" {
		t.Brace().Macro(width).End()
	}

	switch pos {
	case TabularPosDefault:
		// Ignore the parameter
	case TabularPosTop:
		t.Square().Append("t").End()
	case TabularPosBottom:
		t.Square().Append("b").End()
	default:
		panic(fmt.Errorf("invalid TabularPos %d", pos))
	}

	t.Brace().Macro(colDef.Build()).End()

	return t.NL()
}

func (t *tex) Hline() Builder {
	return t.append(util.Hline)
}

func (t *tex) TopRule() Builder {
	return t.append(util.TopRule)
}

func (t *tex) MidRule() Builder {
	return t.append(util.MidRule)
}

func (t *tex) BottomRule() Builder {
	return t.append(util.BottomRule)
}

func (t *tex) EndFirstHead() Builder {
	return t.append(util.EndFirstHead)
}

func (t *tex) EndHead() Builder {
	return t.append(util.EndHead)
}

func (t *tex) EndFoot() Builder {
	return t.append(util.EndFoot)
}

func (t *tex) EndLastFoot() Builder {
	return t.append(util.EndLastFoot)
}

func (t *tex) TabCellBreak() Builder {
	return t.append(` & `)
}

func (t *tex) TabRowEnd() Builder {
	return t.append(` \\`).NL()
}

type TabularPos uint8

const (
	TabularPosDefault = iota
	TabularPosTop
	TabularPosBottom
)

type ColDefBuilder interface {

	// Center justify column
	Center() ColDefBuilder

	// Left justify column
	Left() ColDefBuilder

	// P column is a parbox with the specified width
	P(string) ColDefBuilder

	// Right justify column
	Right() ColDefBuilder

	// Rule adds a vertical rule between columns
	Rule() ColDefBuilder

	// Sep the @{...} column separator width
	Sep(string) ColDefBuilder

	// SepFill Special Separator to fill the available space
	SepFill() ColDefBuilder

	// TopicLongTable sets the ColDefBuilder to generate definition compatible with
	// the topiclongtable package
	TopicLongTable() ColDefBuilder

	// Build the ColDef for the tabular environments.
	//
	// If the builder is nil or no definitions were provided then this
	// will panic with a meaningful message indicating nothing was defined.
	Build() string
}

// ColDef provides a builder that builds the column definitions for a tabular
func ColDef() ColDefBuilder {
	return &colDef{
		prefix: defaultColDefPrefix,
	}
}

type colDef struct {
	s           []string
	prefix      func() string
	notFirstCmd bool
}

func (c *colDef) Build() string {
	if c == nil || len(c.s) == 0 {
		panic("no columns defined for tabular")
	}
	return strings.Join(c.s, "")
}

func (c *colDef) append(s ...string) ColDefBuilder {
	c.s = append(c.s, s...)
	return c
}

func (c *colDef) appendField(s ...string) ColDefBuilder {
	if f := c.prefix(); f != "" {
		c.append(f)
	}
	return c.append(s...)
}

func defaultColDefPrefix() string {
	return ""
}

func (c *colDef) TopicLongTable() ColDefBuilder {
	c.prefix = c.topicLongTablePrefix
	return c
}

func (c *colDef) topicLongTablePrefix() string {
	if c.notFirstCmd {
		return "T"
	}
	c.notFirstCmd = true
	return "F"
}

func (c *colDef) Left() ColDefBuilder {
	return c.appendField("l")
}

func (c *colDef) Center() ColDefBuilder {
	return c.appendField("c")
}

func (c *colDef) Right() ColDefBuilder {
	return c.appendField("r")
}

func (c *colDef) P(s string) ColDefBuilder {
	return c.appendField("p{", s, "}")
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

type FloatPosBuilder interface {
	Bottom() FloatPosBuilder
	Here() FloatPosBuilder
	PageOfFloats() FloatPosBuilder
	Top() FloatPosBuilder

	// ThisFloatOnly used with one of the above, e.g. Here().ThisFloatOnly() = "h!"
	//
	// This will panic if this is the first entry
	ThisFloatOnly() FloatPosBuilder

	// Margin for a normal table, equivalent to Here().Top() = "ht"
	Margin() FloatPosBuilder

	// Wide for a wide table, equivalent to Here().ThisFloatOnly() = "h!"
	Wide() FloatPosBuilder

	// Build the float pos config.
	// If the builder is nil or has no settings defined then this will return ""
	Build() string
}

func FloatPos() FloatPosBuilder {
	return &floatPos{}
}

type floatPos struct {
	s []string
}

func (c *floatPos) Build() string {
	if c == nil {
		return ""
	}
	return strings.Join(c.s, "")
}

func (c *floatPos) append(n string) FloatPosBuilder {
	if c == nil {
		panic("no FloatPosBuilder")
	}

	l := len(c.s)
	switch {
	// Order of these is important!
	case
		// h only allowed in first position
		n == "h" && l == 0,
		// ! only allowed in second position
		n == "!" && l == 1,
		// inserting into second position then first must be h
		l == 1 && c.s[0] == "h",
		// Anything other than ! can be inserted into  first position
		l == 0 && n != "!":
		c.s = append(c.s, n)
		return c

	default:
		panic("cannot set conflicting option: " + n)
	}
}

func (c *floatPos) reset() *floatPos {
	c.s = nil
	return c
}

func (c *floatPos) Top() FloatPosBuilder {
	return c.append("t")
}

func (c *floatPos) Bottom() FloatPosBuilder {
	return c.append("b")
}

func (c *floatPos) Here() FloatPosBuilder {
	return c.append("h")
}

func (c *floatPos) PageOfFloats() FloatPosBuilder {
	return c.append("p")
}

func (c *floatPos) ThisFloatOnly() FloatPosBuilder {
	return c.append("!")
}

func (c *floatPos) Margin() FloatPosBuilder {
	return c.reset().Here().Top()
}

func (c *floatPos) Wide() FloatPosBuilder {
	return c.reset().Here().ThisFloatOnly()
}
