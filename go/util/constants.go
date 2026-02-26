package util

const (
	BaselineSkip     = `\baselineskip`
	BFSeries         = `\bfseries`
	BottomRule       = `\bottomrule`
	Caption          = `\caption`
	Chapter          = `\chapter`
	ClearPage        = `\clearpage`
	Color            = `\color`
	Dots             = `\dots`
	Emph             = `\emph`
	EndHead          = `\endhead`
	EndFirstHead     = `\endfirsthead`
	EndFoot          = `\endfoot`
	EndLastFoot      = `\endlastfoot`
	FootNote         = `\footnote`
	HFill            = `\hfill`
	Hline            = `\hline`
	Index            = `\index`
	ItShape          = `\itshape{}`
	Label            = `\label`
	LaTeX            = `\LaTeX`
	MBox             = `\mbox`
	MidRule          = `\midrule`
	MiniSec          = `\minisec`
	NeedSpace        = `\Needspace`
	NormalFont       = `\normalfont`
	PageLayout       = `\pagelayout`
	Paragraph        = `\paragraph`
	Part             = `\part`
	ProvidesClass    = `\ProvidesClass`
	ProvidesPackage  = `\ProvidesPackage`
	RaggedLeft       = `\raggedleft`
	RaggedRight      = `\raggedright`
	Ref              = `\ref`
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
	TopRule          = `\toprule`
	UsePackage       = `\usepackage`
	XSpace           = `\xspace`
)

// Environments
const (
	Figure       = `figure`
	FigureStar   = `figure*`
	FullWidthPar = `fullwidthpar`
	Itemize      = "itemize"
	LongTable    = `longtable`
	PostItNote   = `PostItNote`
	Table        = "table"
	TableStar    = "table*"
	Tabular      = `tabular`
	TabularStar  = `tabular*`
	WidePar      = `widepar`
	WrapStuff    = `wrapStuff`
	Wide         = "wide"
	Margin       = "margin"
)

// Index references etc
const (
	IndexDefinition = "indexdefinition"
)

const (
	MacroLabelKey = "MacroLabelKey" // State option to store the current macro name, if defined sets the initial name row
)
