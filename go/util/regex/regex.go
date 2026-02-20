package regex

import (
	"fmt"
	"regexp"
	"regexp/syntax"
	"strings"
)

type Builder interface {
	Append(string) Builder

	// Group (...) must be closed with an .End()
	Group(*int) Builder
	// OptionalGroup (...)? must be closed with an .End()
	OptionalGroup(*int) Builder

	// begin a section, append t when End() invoked
	begin(t string) Builder
	// End a block begun with begin, e.g. Group etc
	End() Builder

	// Brace {(...)} must be closed with an .End()
	Brace(*int) Builder
	// OptionalBrace ({(...)})? must be closed with an .End()
	OptionalBrace(*int) Builder

	// Square [(...)] must be closed with an .End()
	Square(*int) Builder
	// OptionalSquare ([(...)])? must be closed with an .End()
	OptionalSquare(*int) Builder

	// WhiteSpace 0 or more whitespace characters
	WhiteSpace() Builder
	// NotWhiteSpace 0 or more non-whitespace characters
	NotWhiteSpace() Builder

	// NotInComment ensure what follows does not have a % before it
	NotInComment(*int) Builder

	// Comment Everything after % on a line
	Comment(*int) Builder

	OneOf(*int, ...string) Builder

	Or() Builder

	StartOfLine() Builder
	EndOfLine() Builder

	// ToggleFlag the syntax.Flags within the regex
	ToggleFlag(syntax.Flags) Builder

	// String version of the regex
	String() string
	// Compile the regex
	Compile() (*regexp.Regexp, error)
	// MustCompile the regex, panics on error
	MustCompile() *regexp.Regexp
}

func New() Builder {
	return &builder{}
}

type builder struct {
	s        []string
	groupNum int
	term     string
	terms    []string
}

func (b *builder) begin(t string) Builder {
	b.terms = append(b.terms, b.term)
	b.term = t
	return b
}

func (b *builder) End() Builder {
	if b.term != "" {
		b.Append(b.term)
	}
	l := len(b.terms) - 1
	if l < 0 {
		panic("Stack empty")
	}
	b.term = b.terms[l]
	b.terms = b.terms[:l]
	return b
}

func (b *builder) Append(s string) Builder {
	b.s = append(b.s, s)
	return b
}

func (b *builder) OptionalGroup(i *int) Builder {
	return b.group(i, `)?`)
}

func (b *builder) Group(i *int) Builder {
	return b.group(i, `)`)
}

func (b *builder) group(i *int, t string) Builder {
	b.groupNum++
	if i != nil {
		if *i > 0 {
			panic("group variable already in use")
		}
		*i = b.groupNum
	}
	return b.Append(`(`).begin(t)
}

func (b *builder) ToggleFlag(f syntax.Flags) Builder {
	var p []string
	if (f & syntax.FoldCase) == syntax.FoldCase {
		p = append(p, "(?i)")
	}
	if (f & syntax.OneLine) == syntax.OneLine {
		p = append(p, "(?m)")
	}
	if (f & syntax.DotNL) == syntax.DotNL {
		p = append(p, "(?s)")
	}
	if (f & syntax.NonGreedy) == syntax.NonGreedy {
		p = append(p, "(?U)")
	}

	if len(p) == 0 {
		panic(fmt.Errorf("invalid Flag %02x", f))
	}

	s := strings.Join(p, "")
	return b.Append(s).
		begin(s)
}

func (b *builder) StartOfLine() Builder {
	return b.Append(`^`)
}

func (b *builder) EndOfLine() Builder {
	return b.Append(`$`)
}

func (b *builder) Or() Builder {
	return b.Append(`|`)
}

func (b *builder) String() string {
	return strings.Join(b.s, "")
}

func (b *builder) Compile() (*regexp.Regexp, error) {
	return regexp.Compile(b.String())
}

func (b *builder) MustCompile() *regexp.Regexp {
	return regexp.MustCompile(b.String())
}

// WhiteSpace match 0 or more whitespace - specifically that in .tex files
func (b *builder) WhiteSpace() Builder {
	return b.Append(`[ \t]*`)
}

// NotWhiteSpace match 0 or more non-whitespace - specifically that in .tex files
func (b *builder) NotWhiteSpace() Builder {
	return b.Append(`[^ \t]*`)
}

func (b *builder) NotInComment(v *int) Builder {
	return b.OptionalGroup(v).Append(`%`).End().Append(`.*`)
}

func (b *builder) Comment(v *int) Builder {
	return b.
		NotWhiteSpace().
		OptionalGroup(nil).
		WhiteSpace().Append(`%`).WhiteSpace().
		Group(v).Append(`.*`).End().
		End().
		EndOfLine()
}

func (b *builder) Brace(v *int) Builder {
	return b.Append(`\{`).
		Group(v).Append(`[^}]+`).End().
		Append(`\}`)
}

func (b *builder) OptionalBrace(v *int) Builder {
	return b.OptionalGroup(nil).Brace(v).End()
}

func (b *builder) Square(v *int) Builder {
	return b.Append(`\[`).
		Group(v).Append(`[^\]]+`).End().
		Append(`\]`)
}

func (b *builder) OptionalSquare(v *int) Builder {
	return b.OptionalGroup(nil).Square(v).End()
}

func (b *builder) OneOf(v *int, options ...string) Builder {
	switch len(options) {
	// Generate nothing
	case 0:
		return b

		// A single entry group
	case 1:
		return b.Group(v).Append(regexp.QuoteMeta(options[0])).End()

	default:
		b1 := b.Group(v).Append(regexp.QuoteMeta(options[0]))
		for _, opt := range options[1:] {
			b1 = b1.Or().Append(regexp.QuoteMeta(opt))
		}
		return b1.End()
	}
}
