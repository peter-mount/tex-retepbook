package util

import "regexp"

const (
	BaselineSkip     = `\baselineskip`
	BottomRule       = `\bottomrule`
	Chapter          = `\chapter`
	ClearPage        = `\clearpage`
	Color            = `\color`
	Emph             = `\emph`
	EndHead          = `\endhead`
	EndFirstHead     = `\endfirsthead`
	EndFoot          = `\endfoot`
	EndLastFoot      = `\endlastfoot`
	Hline            = `\hline`
	ItShape          = `\itshape{}`
	LaTeX            = `\LaTeX`
	MidRule          = `\midrule`
	MiniSec          = `\minisec`
	NeedSpace        = `\Needspace`
	Paragraph        = `\paragraph`
	Part             = `\part`
	Section          = `\section`
	SubSection       = `\subsection`
	SubSubSection    = `\subsubsection`
	SubParagraph     = `\subparagraph`
	TextAsciiTilde   = `\textasciitilde`
	TextAsciiCircum  = `\textasciicircum`
	TextBackSlash    = `\textbackslash`
	TextBF           = `\textbf`
	TextIT           = `\textit`
	TextTT           = `\texttt`
	TextVisibleSpace = `\textvisiblespace`
	TopRule          = `\toprule`
	XSpace           = `\xspace`
)

// Environments
const (
	FullWidthPar = `fullwidthpar`
	WidePar      = `widepar`
)

// Colours
const (
	ParagraphColor = "paragraphcolor"
)

// Index references etc
const (
	IndexDefinition = "indexdefinition"
)

// our macros used in documentation only
const (
	OurDescSetup = `\retepSimpleDescSetup`
	OurDesc      = `\retepSimpleDesc`
)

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
)

var (
	CommentRegex = regexp.MustCompile(CommentPattern)
)
