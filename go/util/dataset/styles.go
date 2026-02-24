package dataset

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	borderLeft  = "border-left"
	borderRight = "border-right"
	display     = "display"
	em          = "em"
	textAlign   = "text-align"
	width       = "width"
	maxWidth    = "max-width"
)

type Style[A any] interface {
	CellWidth(f float64) Style[A]
	AlignRight() Style[A]

	Hidden() Style[A]
	LeftBar() Style[A]
	RightBar() Style[A]

	End() Builder[A]

	appendH(string, string, string) Style[A]
	appendB(string, string, string) Style[A]
}

type style[A any] struct {
	b     Builder[A]
	class string
	col   int
	head  []string
	body  []string
}

func (b *builder[A]) Style(s string) Style[A] {
	i := b.header(s)

	if b.classes[i] == nil {
		b.classes[i] = &style[A]{
			b:     b,
			class: b.tableClass,
			col:   i + 1, // We are 0 based but css is 1 based
		}
	}
	return b.classes[i]
}

func (s *style[A]) End() Builder[A] {
	return s.b
}

func (s *style[A]) build(f func(string, string)) {
	if s != nil {
		if len(s.head) > 0 {
			f(fmt.Sprintf("table.%s thead tr th:nth-child(%d)", s.class, s.col),
				strings.Join(s.head, ";"))
		}
		if len(s.head) > 0 {
			f(fmt.Sprintf("table.%s tbody tr td:nth-child(%d)", s.class, s.col),
				strings.Join(s.body, ";"))
		}
	}
}

func (s *style[A]) appendH(p, t, a string) Style[A] {
	s.head = append(s.head, formatStyle(p, t, a))
	return s
}

func (s *style[A]) appendB(p, t, a string) Style[A] {
	s.body = append(s.body, formatStyle(p, t, a))
	return s
}

func formatStyle(p, t, suff string) string {
	return p + ":" + t + suff
}

// Ftoa converts a float64 to a string.
// This limits the output to 1 decimal place and if it would end with .0 it strips that
func Ftoa(f float64) string {
	s := strconv.FormatFloat(f, 'f', 1, 64)
	return strings.TrimSuffix(s, ".0")
}

func (s *style[A]) CellWidth(f float64) Style[A] {
	return s.appendH(width, Ftoa(f), em).
		appendH(maxWidth, Ftoa(f), em)
}

func (s *style[A]) AlignRight() Style[A] {
	return s.appendB(textAlign, "right", "")
}

func (b *builder[A]) FullWidth() Builder[A] {
	b.fullWidth = true
	return b
}

func (s *style[A]) Hidden() Style[A] {
	return s.appendH(display, "none", "").
		appendB(display, "none", "")
}

func (s *style[A]) LeftBar() Style[A] {
	return s.appendH(borderLeft, "1px solid black", "").
		appendB(borderLeft, "1px solid black", "")
}

func (s *style[A]) RightBar() Style[A] {
	return s.appendH(borderRight, "1px solid black", "").
		appendB(borderRight, "1px solid black", "")
}
