package util

import "regexp"

const (
	BaselineSkip     = `\baselineskip`
	BFSeries         = `\bfseries`
	BottomRule       = `\bottomrule`
	Caption          = `\caption`
	Chapter          = `\chapter`
	ClearPage        = `\clearpage`
	Color            = `\color`
	Emph             = `\emph`
	EndHead          = `\endhead`
	EndFirstHead     = `\endfirsthead`
	EndFoot          = `\endfoot`
	EndLastFoot      = `\endlastfoot`
	FootNote         = `\footnote`
	Hline            = `\hline`
	Index            = `\index`
	ItShape          = `\itshape{}`
	Label            = `\label`
	LaTeX            = `\LaTeX`
	MidRule          = `\midrule`
	MiniSec          = `\minisec`
	NeedSpace        = `\Needspace`
	Paragraph        = `\paragraph`
	Part             = `\part`
	ProvidesClass    = `\ProvidesClass`
	ProvidesPackage  = `\ProvidesPackage`
	RequirePackage   = `\RequirePackage`
	Section          = `\section`
	SideNote         = `\sidenote`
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
	Topic            = `\Topic`
	TopicLine        = `\TopicLine`
	TopRule          = `\toprule`
	UsePackage       = `\usepackage`
	XSpace           = `\xspace`
)

// Environments
const (
	Figure         = `figure`
	FigureStar     = `figure*`
	FullWidthPar   = `fullwidthpar`
	LongTable      = `longtable`
	Table          = "table"
	TableStar      = "table*"
	Tabular        = `tabular`
	TabularStar    = `tabular*`
	TopicLongTable = `topiclongtable`
	WidePar        = `widepar`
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

var (
	CommentRegex = regexp.MustCompile(CommentPattern)
)
