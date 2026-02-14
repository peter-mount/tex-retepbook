package regex

import (
	"regexp"
	"strings"
)

type Builder interface {
	Brace(*int) Builder
	OptionalBrace(*int) Builder

	OptionalSquare(*int) Builder
	Square(*int) Builder

	WhiteSpace() Builder
	NoWhiteSpace() Builder

	OneOf(*int, ...string) Builder

	String() string
	Compile() (*regexp.Regexp, error)
	MustCompile() *regexp.Regexp
}

const (

	// WhiteSpacePattern match 0 or more whitespace - specifically that in .tex files
	WhiteSpacePattern = `[ \t]*`
	// NoWhiteSpacePattern match 0 or more non-whitespace - specifically that in .tex files
	NoWhiteSpacePattern = `[^ \t]*`

	SquareCapturePattern         = `\[([^\]]+)\]`
	OptionalSquareCapturePattern = `(` + SquareCapturePattern + `)?`
	// BraceCapturePattern captures {content} - note does not capture {}.
	// Content is in the added group
	BraceCapturePattern = `\{([^}]+)\}`
	// OptionalBraceCapturePattern is BraceCapturePattern but wrapped in ( )? to make it optional.
	// This adds 2 groups, content in second, first with {}
	OptionalBraceCapturePattern = `(` + BraceCapturePattern + `)?`

	// CommentPattern optional comment at end of the line.
	// The `[^ \t]*` at the start ensures we ignore any non-whitespace before the comment.
	// This relives us from having to do this in patterns including this one.
	//
	// Only the whitespace and % starting the comment is included in the match.
	//
	// This will add 2 groups. One for the entire comment including % and one for the comment sans %
	CommentPattern = NoWhiteSpacePattern + `(` + WhiteSpacePattern + `%` + WhiteSpacePattern + `(.*))?$`
)

func New() Builder {
	return &builder{}
}

type builder struct {
	s        []string
	groupNum int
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

func (b *builder) append(s ...string) *builder {
	b.s = append(b.s, s...)
	return b
}

func (b *builder) capture(v *int) *builder {
	b.groupNum++
	if v != nil {
		*v = b.groupNum
	}
	return b
}

func (b *builder) WhiteSpace() Builder {
	return b.append(WhiteSpacePattern)
}

func (b *builder) NoWhiteSpace() Builder {
	return b.append(NoWhiteSpacePattern)
}

func (b *builder) Comment(v *int) Builder {
	return b.
		capture(nil). // Skip outer capture group
		capture(v).   // capture inner group
		append(CommentPattern)
}

func (b *builder) Brace(v *int) Builder {
	return b.capture(v).append(BraceCapturePattern)
}

func (b *builder) OptionalBrace(v *int) Builder {
	return b.
		capture(nil). // Skip outer capture group
		capture(v).   // capture inner group
		append(OptionalBraceCapturePattern)
}

func (b *builder) Square(v *int) Builder {
	return b.capture(v).append(SquareCapturePattern)
}

func (b *builder) OptionalSquare(v *int) Builder {
	return b.
		capture(nil). // Skip outer capture group
		capture(v).   // capture inner group
		append(OptionalSquareCapturePattern)
}

func (b *builder) OneOf(v *int, options ...string) Builder {
	var s []string
	// Ensure s is regex safe
	for _, opt := range options {
		s = append(s, regexp.QuoteMeta(opt))
	}

	return b.
		capture(v).
		append(`(`, strings.Join(s, `|`), `)`)
}
