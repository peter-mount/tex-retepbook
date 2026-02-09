package parser

import "regexp"

const (
	DefineMacro      = "%%DEFINE "
	RegexMacroPrefix = "%%REGEXMACRO "

	// WhiteSpacePattern match 0 or more whitespace - specifically that in .tex files
	WhiteSpacePattern = `[ \t]*`
	// NoWhiteSpacePattern match 0 or more non-whitespace - specifically that in .tex files
	NoWhiteSpacePattern = `[^ \t]*`

	SquareCapturePattern = `\[([^\]]+)\]`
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

	IndexDefinition = "indexdefinition"
)

var (
	CommentRegex = regexp.MustCompile(CommentPattern)
)
