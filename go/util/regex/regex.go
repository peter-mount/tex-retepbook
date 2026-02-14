package regex

import (
	"github.com/peter-mount/retep/go/util"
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
	return b.append(util.WhiteSpacePattern)
}

func (b *builder) NoWhiteSpace() Builder {
	return b.append(util.NoWhiteSpacePattern)
}

func (b *builder) Comment(v *int) Builder {
	return b.
		capture(nil). // Skip outer capture group
		capture(v).   // capture inner group
		append(util.CommentPattern)
}

func (b *builder) Brace(v *int) Builder {
	return b.capture(v).append(util.BraceCapturePattern)
}

func (b *builder) OptionalBrace(v *int) Builder {
	return b.
		capture(nil). // Skip outer capture group
		capture(v).   // capture inner group
		append(util.OptionalBraceCapturePattern)
}

func (b *builder) Square(v *int) Builder {
	return b.capture(v).append(util.SquareCapturePattern)
}

func (b *builder) OptionalSquare(v *int) Builder {
	return b.
		capture(nil). // Skip outer capture group
		capture(v).   // capture inner group
		append(util.OptionalSquareCapturePattern)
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
