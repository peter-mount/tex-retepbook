package builder

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"strconv"
	"strings"
)

type Builder interface {
	// Build the TeX output
	Build() string

	WithEscape(Escaper, func(Builder) error) error

	// Using Handler to create custom content
	Using(Handler) Builder

	WithKey(context.Context) context.Context

	// Include another builders content in this one
	Include(Builder) Builder

	append(...string) Builder

	// Append string passing it to the declared escaper
	Append(string) Builder

	// AppendPlain appends string using the default escaper
	AppendPlain(string) Builder

	// AppendN appends an integer
	AppendN(int) Builder

	// Macro appends string with no escaping
	Macro(string) Builder

	begin(terminator func()) Builder
	End() Builder

	If(b bool, true Handler) Builder
	IfElse(b bool, true, false Handler) Builder

	NL() Builder
	NewLine() Builder
	Para() Builder

	// BeginGroup needs End() called to complete
	BeginGroup() Builder

	// Brace needs End() called to complete
	Brace() Builder
	// Square needs End() called to complete
	Square() Builder

	Comment(string) Builder

	// Begin needs End() called to complete
	Begin(env string) Builder
	// BeginListing needs End() called to complete
	BeginListing() Listing
	// BeginListingPlain needs End() called to complete
	BeginListingPlain() Listing

	NeedSpace(string) Builder
	ClearPage() Builder
	// SectionType needs End() called to complete
	SectionType(name string) Builder
	// Part needs End() called to complete
	Part() Builder
	//Chapter needs End() called to complete
	Chapter() Builder
	//Section needs End() called to complete
	Section() Builder
	//SubSection needs End() called to complete
	SubSection() Builder
	//SubSubSection needs End() called to complete
	SubSubSection() Builder
	//Paragraph needs End() called to complete
	Paragraph() Builder
	//SubParagraph needs End() called to complete
	SubParagraph() Builder
	//MiniSec needs End() called to complete
	MiniSec() Builder

	Caption(c string) Builder
	Index() Builder
	Label(c string) Builder
	FootNote() Builder
	SideNote() Builder

	BFSeries() Builder
	Color(c string) Builder
	Emph() Builder
	ItShape() Builder
	NormalFont() Builder
	TextBF() Builder
	TextIT() Builder
	TextTT() Builder

	// TableMargin short for Table(FloatPos().Margin(), caption, label)
	TableMargin(caption, label string) Builder
	// TableWide short for TableStar(FloatPos().Wide(), caption, label)
	TableWide(caption, label string) Builder

	Figure(pos FloatPosBuilder, caption, label string) Builder
	FigureStar(pos FloatPosBuilder, caption, label string) Builder
	Table(pos FloatPosBuilder, caption, label string) Builder
	LongTable(colDef ColDefBuilder, caption, label string) Builder
	Tabular(pos TabularPos, colDef ColDefBuilder) Builder
	TabularStar(width string, pos TabularPos, colDef ColDefBuilder) Builder
	Hline() Builder
	TopRule() Builder
	MidRule() Builder
	BottomRule() Builder
	EndFirstHead() Builder
	EndHead() Builder
	EndFoot() Builder
	EndLastFoot() Builder
	TabCellBreak() Builder
	TabRowEnd() Builder

	MacroName(macroName string) Builder
	CounterIndex(macroName, reference string) Builder
	EnvironmentIndex(macroName, reference string) Builder
	IndexMacro(name, title, reference string) Builder
	IndexMacro2(name, title, titleStyle, reference string) Builder
	IndexMacro3(name, sortPrefix, title, titleStyle, reference string) Builder
	LengthIndex(macroName, reference string) Builder
	MacroIndex(macroName, reference string) Builder
	ValueIndex(group, macroName, reference string) Builder

	Def() Builder
	Dots() Builder
	HFill() Builder
	//MBox needs End() called to complete
	MBox() Builder
	// Space "\ "
	Space() Builder
	// SoftSpace " "
	SoftSpace() Builder
	// NBSpace "~"
	NBSpace() Builder
	XSpace() Builder
	VisibleSpace() Builder
	TextSection() Builder

	VPageRef(label string) Builder
	VPageRef2(thisPage, label string) Builder
	VRef(label string) Builder
	VRefSide(name, label string) Builder
	VRefSideS(name, label string) Builder
	VRefSideQ(name, label string) Builder
	VRefSidePlain(name, label string) Builder
	VRefSideSection(name, label string) Builder
	VRefMargin(name, label string) Builder

	PageLayout(string) Builder
	WidePar() Builder
	FullWidthPar() Builder

	PgfKeys() Builder
	PgfKey(name string) Builder
	PgfKeyEnd() Builder
	PgfKeySet(name string) Builder
	PgfKeyBlock(name string) Builder
}

type Escaper func(string, Builder) Builder

type tex struct {
	s           []string
	state       *texState
	stack       []*texState
	inLongTable bool
	escaper     Escaper
}

type texState struct {
	terminator func()
}

// TeX returns a new Builder
func TeX() Builder {
	return &tex{}
}

func (t *tex) WithEscape(escaper Escaper, f func(Builder) error) error {
	// Preserve previous stack and escaper
	oldEscaper := t.escaper
	oldStack := t.stack
	defer func() {
		// Call End() for any unclosed blocks within this call
		for len(t.stack) > 0 {
			t.End()
		}

		// Restore the previous state
		t.stack = oldStack
		t.escaper = oldEscaper
	}()

	// Start a new stack with the escaper
	t.stack = nil
	t.escaper = escaper
	return f(t)
}

func (t *tex) Build() string {
	t.trace("Build")

	if t.escaper != nil {
		panic("Build() called from within WithEscape block")
	}

	// Terminate the stack
	for len(t.stack) > 0 {
		t.End()
	}

	return strings.Join(t.s, "")
}

func (t *tex) Using(h Handler) Builder {
	return h.Do(t)
}

func (t *tex) Include(b Builder) Builder {
	if bT, ok := b.(*tex); ok {
		t.s = append(t.s, bT.s...)
	} else {
		panic(fmt.Errorf("unsupported Builder %v", b))
	}
	return t
}

func (t *tex) Append(s string) Builder {
	if t.escaper != nil {
		return t.escaper(s, t)
	}

	return t.append(util.TexEscape(s))
}

func (t *tex) AppendPlain(s string) Builder {
	return t.append(util.TexEscape(s))
}

func (t *tex) AppendN(i int) Builder {
	return t.append(strconv.Itoa(i))
}

func (t *tex) append(s ...string) Builder {
	t.s = append(t.s, s...)
	return t
}

func (t *tex) Macro(s string) Builder {
	return t.append(s)
}

func (t *tex) begin(terminator func()) Builder {
	t.stack = append(t.stack, t.state)
	t.state = &texState{
		terminator: terminator,
	}
	t.trace("Begin")
	return t
}

// trace used for debugging stacks
func (t *tex) trace(s string) {
	//fmt.Printf("%03d:%s\n", len(t.stack), s)
}

func (t *tex) End() Builder {
	t.trace("End")
	l := len(t.stack)
	if l == 0 {
		panic("Stack Empty")
	}

	if t.state.terminator != nil {
		t.state.terminator()
	}

	t.state = t.stack[l-1]
	t.stack = t.stack[:l-1]

	return t
}

func (t *tex) Brace() Builder {
	t.trace("Brace")
	return t.
		append(`{`).
		begin(func() {
			t.trace("End Brace")
			t.append(`}`)
		})
}

func (t *tex) Square() Builder {
	t.trace("Square")
	return t.
		append(`[`).
		begin(func() {
			t.trace("End Square")
			t.append(`]`)
		})
}

func (t *tex) Comment(s string) Builder {
	return t.Macro("% ").AppendPlain(s).NL()
}

func (t *tex) BeginGroup() Builder {
	t.trace("BeginGroup")
	return t.
		append(`\begingroup`).
		begin(func() {
			t.trace("End BeginGroup")
			t.append(`\endgroup`)
		})
}
