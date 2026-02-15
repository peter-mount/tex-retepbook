package util

const (
	BaselineSkip             = `\baselineskip`
	BFSeries                 = `\bfseries`
	BottomRule               = `\bottomrule`
	Caption                  = `\caption`
	Chapter                  = `\chapter`
	ClearPage                = `\clearpage`
	Color                    = `\color`
	Dots                     = `\dots`
	Emph                     = `\emph`
	EndHead                  = `\endhead`
	EndFirstHead             = `\endfirsthead`
	EndFoot                  = `\endfoot`
	EndLastFoot              = `\endlastfoot`
	FootNote                 = `\footnote`
	Hline                    = `\hline`
	Index                    = `\index`
	ItShape                  = `\itshape{}`
	Label                    = `\label`
	LaTeX                    = `\LaTeX`
	MBox                     = `\mbox`
	MidRule                  = `\midrule`
	MiniSec                  = `\minisec`
	NeedSpace                = `\Needspace`
	PageLayout               = `\pagelayout`
	Paragraph                = `\paragraph`
	Part                     = `\part`
	ProvidesClass            = `\ProvidesClass`
	ProvidesPackage          = `\ProvidesPackage`
	RequirePackage           = `\RequirePackage`
	Section                  = `\section`
	SideNote                 = `\sidenote`
	SubSection               = `\subsection`
	SubSubSection            = `\subsubsection`
	SubParagraph             = `\subparagraph`
	TextAsciiTilde           = `\textasciitilde`
	TextAsciiCircum          = `\textasciicircum`
	TextBackSlash            = `\textbackslash`
	TextBF                   = `\textbf`
	TextIT                   = `\textit`
	TextTT                   = `\texttt`
	TextVisibleSpace         = `\textvisiblespace`
	Topic                    = `\Topic`
	TopicLine                = `\TopicLine`
	TopicSetContinuationCode = `\TopicSetContinuationCode`
	TopRule                  = `\toprule`
	UsePackage               = `\usepackage`
	XSpace                   = `\xspace`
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

	Wide   = "wide"
	Margin = "margin"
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
)
