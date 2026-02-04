%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%
% retepbook
% LaTeX Class
% Version 0.0.1 (2025/05/21)
%
% Authors:
% Peter T Mount (peter@retep.org.uk)
%
%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%

\NeedsTeXFormat{LaTeX2e}
\ProvidesClass{retepbook}[2025/04/21 v0.0.1 retepbook]
\newcommand{\retepbook@baseclass}{retep-kaobook}

% Set the default options
\PassOptionsToClass{a5paper}{\retepbook@baseclass}
\PassOptionsToClass{fontsize=10pt}{\retepbook@baseclass}
\PassOptionsToClass{twoside=true}{\retepbook@baseclass}
\PassOptionsToClass{numbers=noenddot}{\retepbook@baseclass}
\PassOptionsToClass{fontmethod=tex}{\retepbook@baseclass}
\PassOptionsToClass{titlepage=true}{\retepbook@baseclass}

% Pass through any other options to the base class
\DeclareOption*{\PassOptionsToClass{\CurrentOption}{\retepbook@baseclass}}

\ProcessOptions\relax % Process the options

\LoadClass{\retepbook@baseclass} % Load the base class

\RequirePackage{retep}				% Load the code common to all classes
\RequirePackage{pgfkeys}			% key support
\RequirePackage{pgffor}
\RequirePackage{tikz}
\usetikzlibrary{math,graphs,shapes.misc,positioning,arrows.meta}

\RequirePackage{retep-common}		% Common support
\RequirePackage{retep-color}		% Color definitions
\RequirePackage{retep-part}			% Part management
\RequirePackage{retep-appendix}		% Appendix management
\RequirePackage{retep-index}		% Index management
\RequirePackage{retep-paper}		% Common support
\RequirePackage{retep-refs}			% References
\RequirePackage{retep-listings}		% Generic listings
\RequirePackage{retep-console}		% Console listings

% Choose the language
\ifxetexorluatex
	\usepackage{polyglossia}
	\setmainlanguage{english}
\else
	\usepackage[english]{babel} % Load characters and hyphenation
\fi
\usepackage[english=british]{csquotes}	% English quotes
\usepackage{longtable}

% numprint forced into English as it default to German otherwise
\usepackage{numprint}\npstyleenglish

\RequirePackage[disablepatch=caption]{tocbasic} % Required to customise the TOC

%----------------------------------------------------------------------------------------
\addbibresource{main.bib} % Bibliography file

%----------------------------------------------------------------------------------------
%	TOC, LOF & LOT
%----------------------------------------------------------------------------------------
% Show an entry for the TOC's in the TOC
\setuptoc{toc}{totoc}
\setuptoc{lof}{totoc}
\setuptoc{lot}{totoc}
\setuptoc{lol}{totoc}

% Choose the levels in table of contents
\setcounter{tocdepth}{\subsectiontocdepth}

%----------------------------------------------------------------------------------------
% Environment which can temporarily switch to an alternate layout without having to
% start a fresh page.
%
% see margincontent and widecontent
%
% Note:	This differs to the layout's as here we clear the page AFTER the content whilst
%		the layouts clear the page before the content.
%----------------------------------------------------------------------------------------
\newenvironment{@retep@book@content}[1]{%
	\begingroup%							env uses group to save existing layout
	\let\@retep@book@origCP=\clearpage%		save current \clearpage
	\def\clearpage{}%						disable clear page so newgeometry doesn't start new page
	#1%										set the geometry
	\def\clearpage{\@retep@book@origCP}%	restore \clearpage for content
}{%
	\clearpage%								Clear the current page - needed else left pages with longtable do not align
	\endgroup%								restore to original layout and settings
}

%----------------------------------------------------------------------------------------
% Reduce margins by 1cm to give us a bit more room for content with A5 paper
%
% We were able to add 10mm to textwidth pushing the unchanged margin towards the outer
% edge of the page.
%----------------------------------------------------------------------------------------
\renewcommand{\marginlayout}{%
	\newgeometry{
		top=27.4\vscale,
		bottom=27.4\vscale,
		inner=24.8\hscale,
		textwidth=117\hscale, % was 107
		marginparsep=6.2\hscale,
		marginparwidth=47.7\hscale, % was 47.7
	}%
	\recalchead%
	\widelayoutfalse%
}

% margincontent environment
\def\margincontent{\@retep@book@content{\marginlayout}}
\def\endmargincontent{\end@retep@book@content}

%----------------------------------------------------------------------------------------
% Update widelayout to fix positioning of header/footer so they match the updated
% marginlayout changes.
%
% Here the original in kao set outer but not textwidth so here
% we don't set outer and set textwidth to a value that includes
% the textwidth+marginparsep+marginparwidth set in marginlayout so page numbers now match.
%----------------------------------------------------------------------------------------
\renewcommand{\widelayout}{%
	\newgeometry{
		top=27.4\vscale,
		bottom=27.4\vscale,
		inner=24.8\hscale,
		%outer=24.8\hscale,		% Removed as causes everything to indent
		textwidth=170.9\hscale, % = 117 + 47.7 + 6.2 from marginlayout
		marginparsep=0mm,
		marginparwidth=0mm,
	}%
	\recalchead%
	\widelayouttrue%
}

% widecontent environment
\def\widecontent{\@retep@book@content{\widelayout}}
\def\endwidecontent{\end@retep@book@content}

%----------------------------------------------------------------------------------------
% Our chapter style based on The Kao style.
%
% This has minor changes so that the chapter titles are in the same place if the
% page uses either of our updated marginlayout or widelayout.
%
% Note:		The \if@mainmatter\else\f in here is so that the vertical rule that usually
%			separates the Chapter title from the Chapter Number is only shown if
%			the Chapter is in the mainmatter.
%
%			As Chapter's have no numbers in the frontmatter or backmatter there's no
%			point in having that bit of styling and also, for some lists/indices it can
%			cover other content in the header.
%
%			However, in either case, the Chapter's title is still rendered in the same
%			position so they are consistent across all three matter's.
%
% That said, in general, this chapterstyle should probably only be used in the mainmatter
% and perhaps either we change stiles within the matter or get this style to handle
% a different rendering on non-mainmatter pages?
%----------------------------------------------------------------------------------------
\DeclareDocumentCommand{\chapterstyleretep}{}{%
    \IfWideLayout{%
    	% WIDE LAYOUT
		\renewcommand*{\chapterformat}{%
			\mbox{\chapappifchapterprefix{\nobreakspace}\scalebox{2.85}{\thechapter\autodot}}%
		}%
		\renewcommand\chapterlinesformat[3]{%
			\vspace{3.5\vscale}%
			\if@twoside%
				\Ifthispageodd{%
					% Odd/Right-hand side, normal location
					\smash{\makebox[0pt][l]{% 117\hscale replacing \textwidth-6.2\hscale else chapter title is too far right
						% Rule when in mainmatter
						\if@mainmatter%
							% Chapter title
							\parbox[b]{117\hscale}{\flushright{##3}}%
							\makebox[6.2\hscale][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}%
							% Chapter number
							\parbox[b]{47.7\hscale}{##2}%
						\else%
							% Chapter title
							\parbox[b]{170\hscale}{\centering{##3}}%
						\fi%
					}}%
				}{
					% Even/Left-hand side, not used that often
					\smash{\makebox[\textwidth][r]{% removed +6.2\hscale to fit on left
						% Chapter number
						\parbox[b]{47.7\hscale + 6.2\hscale}{\flushright{##2}}%
						% Rule when in mainmatter
						\if@mainmatter
							%\makebox[6.2\hscale][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}%
							% Chapter title
							\parbox[b]{117\hscale}{\flushleft{##3}}%
						\else%
							% Chapter title
							\parbox[b]{170\hscale}{\centering{##3}}%
						\fi%
					}}%
				}
			\else%
				% Single sided docs, not used that often, shows the same as Odd above
				\smash{\makebox[0pt][l]{%
					% Rule when in mainmatter
					\if@mainmatter
						% Chapter title
						\parbox[b]{117\hscale}{\flushright{##3}}%
						%\makebox[6.2\hscale][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}%
						% Chapter number
						\parbox[b]{47.7\hscale}{##2}%
					\else%
						% Chapter title
						\parbox[b]{170\hscale}{\centering{##3}}%
					\fi%
				}}%
			\fi%
		}%
	}{%
		% MARGIN LAYOUT
		\renewcommand*{\chapterformat}{%
			\mbox{\chapappifchapterprefix{\nobreakspace}\scalebox{2.85}{\thechapter\autodot}}%
		}%
		\renewcommand\chapterlinesformat[3]{%
			% Here param 2 is chapter number, param 3 title
			\vspace{3.5\vscale}%
			\if@twoside%
				\Ifthispageodd{%
					% Odd/Right-hand side, normal location
					\smash{\makebox[0pt][l]{%
						% Rule when in mainmatter
						\if@mainmatter%
							% Chapter title
							\parbox[b]{117\hscale}{\flushright{##3}}%
							\makebox[\marginparsep][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}%
							% Chapter number
							\parbox[b]{\marginparwidth}{##2}%
						\else%
							% Chapter title
							\parbox[b]{170\hscale}{\flushright{##3}}%
						\fi%
					}}%
				}{
					% Even/Left-hand side, not used that often
					\smash{\makebox[\textwidth][r]{%
						% Rule when in mainmatter
						\if@mainmatter%
							% Chapter number
							\parbox[b]{\marginparwidth}{\flushright{##2}}%
							\makebox[\marginparsep][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}%
							% Chapter title
							\parbox[b]{\textwidth}{\flushleft{##3}}%
						\else%
							% Chapter number
							\parbox[b]{170\hscale}{\flushright{##2}}%
						\fi%
					}}%
				}
			\else%
				% Single sided docs, not used that often, shows the same as Odd above
				\smash{\makebox[0pt][l]{%
					% Rule when in mainmatter
					\if@mainmatter%
						% Chapter title
						\parbox[b]{117\hscale}{\flushright{##3}}%
						\makebox[\marginparsep][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}%
						% Chapter number
						\parbox[b]{\marginparwidth}{##2}%
					\else%
						% Chapter title
						\parbox[b]{170\hscale}{\flushright{##3}}%
					\fi%
				}}%
			\fi%
		}%
	}%
	\RedeclareSectionCommand[beforeskip=0cm,afterskip=10\vscale]{chapter}%
	\setlength{\mtocshift}{-3.5\vscale}%
}
%----------------------------------------------------------------------------------------
% Page footers
%----------------------------------------------------------------------------------------
\def\defaultpagefooter{
	\if@twoside%
	\Ifthispageodd{Odd \@subtitle%
	}{Even \@subtitle%
	}
	\else%
	% Single sided documents, same as Odd pages
	\@subtitle%
	\fi%
}%

%----------------------------------------------------------------------------------------
% Load mathematical packages for theorems and related environments
\usepackage[framed=true]{retep-kaotheorems}

%\graphicspath{{examples/documentation/images/}{images/}} % Paths in which to look for images

% Make LaTeX produce the files required to compile the index.
% options=-s index uses our index.ist file to configure how the index looks
%
% Note:	As we default to A5 then use a 2 column index - matches the style of book
%		we are going for from the 1980's and makes sense as there's not as much room
%		with A5 compared to A4 where 3 columns look better
%\makeindex[columns=2, title=Alphabetical Index, intoc, options=-s index]

\makeglossaries % Make LaTeX produce the files required to compile the glossary
%\input{glossary.tex} % Include the glossary definitions

\makenomenclature % Make LaTeX produce the files required to compile the nomenclature

% Reset sidenote counter at chapters
%\counterwithin*{sidenote}{chapter}

%----------------------------------------------------------------------------------------
% Front matter
%
% This generates the front matter including the TOC's.
%
% The list of Figures, Tables, Listings and Nomenclature will appear if their respective
% aux files exist.
%
% For the notation/nomenclature page you need to run the following to generate the .nls file
% from the .nlo file LaTeX will generate on the first pass:
%
%	makeindex main.nlo -s nomencl.ist -o main.nls
%----------------------------------------------------------------------------------------

% Handles defining the dedication from pgfkeys, including it in the TOC
\def\@retep@fm@dedi#1{\dedication{\addcontentsline{toc}{chapter}{Dedication}{#1}}}

% save the existing \frontmatter and add a hook so we only run it once
\let\retep@fm@oldfrontmatter\frontmatter % Store the old command
\gdef\@retep@fm@frontmatter{
	% ensure we run only once
	\gdef\@retep@fm@frontmatter{}
	\retep@fm@oldfrontmatter
}

% \@retep@fm@maketitle make titles and configure chapters but only once
\gdef\@retep@fm@maketitle{%
	% ensure we run only once
	\gdef\@retep@fm@maketitle{}%
	\@retep@fm@frontmatter% If not yet run
	\maketitle%
	\chapterstyleretep%
	%----------------------------------------------------------------------------------------
	% Page number on chapter pages
	% https://github.com/fmarotta/kaobook/issues/131#issuecomment-825535103
	%----------------------------------------------------------------------------------------
	\renewcommand{\chapterpagestyle}{pagenum.scrheadings}%
}

% Handle the toc's
\gdef\@retep@fm@endIndex{}% Default do nothing if endIndex called
\gdef\@retep@fm@startIndex{
	% get endIndex to close this group but only once
	\gdef\@retep@fm@endIndex{
		% ensure we run only once
		\gdef\@retep@fm@endIndex{}
		% restore state
		\endgroup
	}
	% ensure we run only once
	\gdef\@retep@fm@startIndex{}
	% run maketitle if not yet run
	\@retep@fm@maketitle
	\begingroup % Local scope for the following commands
	% Define the style for the TOC, LOF, and LOT
	%\setstretch{1} % Uncomment to modify line spacing in the ToC
	%\hypersetup{linkcolor=blue} % Uncomment to set the colour of links in the ToC
	% Manually adjust the height of the ToC pages
	\setlength{\textheight}{230\hscale}%
	% Turn on compatibility mode for the etoc package
	\etocclasstocstyle% "toc display" as if etoc was not loaded
	% replaces \etocstandarddisplaystyle 
	\etocstandardlines % "toc lines as if etoc was not loaded
	% TODO look at \etocsetstyle{part} for changing color of part headings
}
% \@retep@fm@startIndex@a calls \@retep@fm@startIndex but then ensures we have
% no blank pages from this point until the end of the frontmatter
\gdef\@retep@fm@startIndex@a{
	\gdef\@retep@fm@startIndex@a{}
	\@retep@fm@startIndex%
	% Forces pages to follow without blanks
	\let\cleardoublepage\clearpage%
}

% TOC run only once
\gdef\@retep@fm@toc{
	% ensure we run only once
	\gdef\@retep@fm@toc{}
	% Ensure startIndex has run
	\@retep@fm@startIndex
	\tableofcontents
}

% Nomenclature run once
\gdef\@retep@fm@nom{
	% ensure we run only once
	\gdef\@retep@fm@nom{}
	% Ensure startIndex has run but also ensure pages follow with no blanks
	\@retep@fm@startIndex@a
	\printnomenclature
}
% Used by pgfkeys below to set the nomenclature config
\def\@retep@fm@nom@name##1{\renewcommand{\nomname}{##1}}
\def\@retep@fm@nom@preamble##1{\renewcommand{\nompreamble}{##1}}
\def\@retep@fm@nom@labelWidth##1{\renewcommand{\nomlabelwidth}{##1}}

\pgfkeys{/retep/book/front/.cd,
	% Document settings
	subject/.code={\subject{#1}},
	titlehead/.code={\titlehead{#1}},
	title/.code={\title{#1}},
	subtitle/.code={\subtitle{#1}},
	author/.code={\author{#1}},
	%author2/.code 2 args={\author[#1]{#2}},
	date/.code={\date{#1}},
	publishers/.code={\publishers{#1}},
	edition/.code={\edition{#1}},
	volume/.code={\volume{#1}},
	% Front matter handlers
	extratitle/.code={\@retep@fm@frontmatter\extratitle{#1}},
	frontispiece/.code={\@retep@fm@frontmatter\frontispiece{#1}},
	lowertitleback/.code={\@retep@fm@frontmatter\lowertitleback{#1}},
	uppertitleback/.code={\@retep@fm@frontmatter\uppertitleback{#1}},
	dedication/.code={\@retep@fm@frontmatter\@retep@fm@dedi{#1}},
	preface/.code={\@retep@fm@maketitle\addPreface{Preface}{#1}},
	titled preface/.code 2 args={\@retep@fm@maketitle\addPreface{#1}{#2}},
	% Front matter index handlers
	toc/.code={\@retep@fm@toc},
	% Nomenclature handlers
	nomenclature/.code={\@retep@fm@nom},% Include the nomenclature at this point
	nomenclature/name/.code={\@retep@fm@nom@name{#1}},% 				Set name
	nomenclature/preamble/.code={\@retep@fm@nom@preamble{#1}},% 		Set preamble text
	nomenclature/label width/.code={\@retep@fm@nom@labelWidth{#1}},%	Override label width
	% Select a paper for the blank pages
	blank pages/.code={\pgfqkeys{/retep/paper}{#1}},
}

% Setup default config AFTER we have defined the keys above
\pgfkeys{/retep/book/front/.cd,
	nomenclature/name={Notation},
	nomenclature/preamble={The next list describes the symbols that will be later used within the body of the book.},
	nomenclature/label width={2cm},
}

% renew \frontmatter to run our version
\renewcommand{\frontmatter}[1][]{%
	\pgfqkeys{/retep/book/front}{#1}%
	\@retep@fm@frontmatter% In case we haven't yet run
	\@retep@fm@maketitle% Again if not yet run
	\@retep@fm@toc% Output the table of contents if not yet done
	\@retep@fm@endIndex%\endgroup created by toc or any other toc entries%
}

%----------------------------------------------------------------------------------------
% mainmatter
%
% This ensures we have our specific styles configured before the content
%----------------------------------------------------------------------------------------

\pgfkeys{/retep/book/main/.cd,
	% Select a paper for the blank pages
	blank pages/.code={\pgfqkeys{/retep/paper}{#1}},
	copy to part reverse/.forward to=/retep/paper/copy to part reverse,
}

% mainmatter doesn't need keys so we just pass any to retepPaper
\let\retep@oldmainmatter\mainmatter
\renewcommand{\mainmatter}[1][]{
	\retep@oldmainmatter% run old command
	\chapterstyleretep%
	\pgfqkeys{/retep/book/main}{#1}% any paper config
}

%----------------------------------------------------------------------------------------
% Back matter
%
% This generates the back matter including the LOx's & Indices.
%
% The list of Figures, Tables, Listings and Index will appear if their respective
% aux files exist.
%----------------------------------------------------------------------------------------
\newif\ifindexrecursion\indexrecursionfalse% Undocumented, figure it out in the source ;-)

% \@retep@bm@start	starts the backmatter
% \@retep@bm@end	ends the backmatter. Initially does nothing until \@retep@bm@start runs
\gdef\@retep@bm@end{}
\gdef\@retep@bm@start{\@retep@bm@start@b}
\gdef\@retep@bm@start@b{
	% Ensure we run only once and define \@retep@bm@end to end the backmatter
	\gdef\@retep@bm@start{}
	\gdef\@retep@bm@end{
		% Ensure end runs just once
		\gdef\@retep@bm@end{}
		% clean up
		\endgroup
		% Restore start so it can run again
		\gdef\@retep@bm@start{\@retep@bm@start@b}
	}
	\begingroup % Local scope for the following commands
	% Define the style for the TOC, LOF, and LOT
	% Manually adjust the height of the ToC pages
	\setlength{\textheight}{230\hscale}%
	% Turn on compatibility mode for the etoc package
	\etocstandarddisplaystyle % "toc display" as if etoc was not loaded
	\etocstandardlines % "toc lines as if etoc was not loaded
}

% used by lof,lol etc to inhibit double pages
\gdef\@retep@bm@start@a{
	\gdef\@retep@bm@start@a{}
	\@retep@bm@start
	% see below but this forces pages to follow without blanks
	\let\cleardoublepage\clearpage%
}

% \@retep@bm@backmatter is our implementation of \backmatter which we
% will override later in this file
\let\@retep@oldbackmatter\backmatter% store old command
\gdef\@retep@bm@backmatter{
	% clear \@retep@bm@backmatter so it will only run once
	\gdef\@retep@bm@backmatter{}
	% This inserts any appendices before the backmatter truely starts
	\@retep@appdx@insert%
	% recursion, see the index entry for recursion in the first edition of the
	% C reference manual on what it does
	% Must be on last page of content before backmatter starts
	\ifindexrecursion\newcommand\recursionindex[1]{\thepage}\index{recursion|recursionindex}\fi%
	%
	\@retep@oldbackmatter% Run the original command
	\pagestyle{scrheadings}% set normal page style
	\chapterstyleretep% chapter styles
	\pgfqkeys{/retep/paper}{default}% default paper
}

% \@retep@bm@lof runs \listoffigures just once, hence if in frontmatter then
% it is not included in the backmatter.
\gdef\@retep@bm@lof{
	\gdef\@retep@bm@lof{}
	\@retep@bm@start@a
	\listoffigures
}

% \@retep@bm@lol runs \listoflstlistings just once, hence if in frontmatter then
% it is not included in the backmatter.
\gdef\@retep@bm@lol{
	\gdef\@retep@bm@lol{}
	\@retep@bm@start@a
	\listoflstlistings
}

% \@retep@bm@lot runs \listoftables just once, hence if in frontmatter then
% it is not included in the backmatter.
\gdef\@retep@bm@lot{
	\gdef\@retep@bm@lot{}
	\@retep@bm@start@a
	\listoftables
}

% \@retep@bm@bib handles the bibliography just once, hence if in frontmatter then
% it is not included in the backmatter.
\gdef\@retep@bm@bib{
	\gdef\@retep@bm@bib{}
	\@retep@bm@end
	% Prepend this text to the bibliography
	\defbibnote{bibnote}{Here are the references in citation order.\par\bigskip}%
	% Add the bibliography heading to the ToC, set the title of the bibliography and output the bibliography note
	\printbibliography[heading=bibintoc, title=Bibliography, prenote=bibnote]%
}

% \@retep@bm@glos handles the glossary just once, hence if in frontmatter then
% it is not included in the backmatter.
\gdef\@retep@bm@glos{
	\gdef\@retep@bm@glos{}
	\@retep@bm@end
	% Set the style of the glossary (see https://en.wikibooks.org/wiki/LaTeX/Glossary for a reference)
	\setglossarystyle{listgroup}%
	% Output the glossary, 'title' is the chapter heading for the glossary, toctitle is the table of contents heading
	\printglossary[title=Special Terms, toctitle=List of Terms]%
}

% \@retep@bm@index handles the index just once.
\gdef\@retep@bm@index{
	\gdef\@retep@bm@index{}
	\@retep@bm@end
	%\printindex % Output the index
	\pgfkeys{/retep/book/index/print index}
}

% The default order of the backmatter. This is run in a couple of places to
% ensure we keep things in the correct order
\def\@retep@bm@finish{
	% Incase none got run, run the defaults
	\@retep@bm@backmatter
	% This is the default order. If any of these have already been run then
	% they are ignored here but those not yet run will be handled now
	\@retep@bm@lof%		1 List of Figures
	\@retep@bm@lot%		2 List of Tables
	\@retep@bm@lol%		3 List of Listings
	\@retep@bm@bib%		4 Bibliography
	\@retep@bm@glos%	5 Glossary
	\@retep@bm@index%	6 Index(es)
}

% \@retep@bm@pad{number}{style} pad to number pages using style
\def\@retep@bm@pad#1#2{\pgfqkeys{/retep/paper}{#2,pad pages multiple=#1}}

\pgfkeys{/retep/book/back/.cd,
	% Include list of Figures at the point this is called
	% instead of the default position in the backmatter
	lof/.code={\@retep@bm@lof},
	% Include list of Listings at the point this is called
	% instead of the default position in the backmatter
	lol/.code={\@retep@bm@lol},
	% Include list of Tables at the point this is called
	% instead of the default position in the backmatter
	lot/.code={\@retep@bm@lot},
	% Include Bibliography at the point this is called
	% instead of the default position in the backmatter
	bibliography/.code={\@retep@bm@bib},
	bib/.code={\@retep@bm@bib},
	% Include Glossary at the point this is called
	% instead of the default position in the backmatter
	glossary/.code={\@retep@bm@gloss},
	glos/.code={\@retep@bm@gloss},
	% Include Indices at the point this is called
	% instead of the default position in the backmatter
	index/.code={\@retep@bm@index},
	% Lets leave this one undocumented ;-) Look at the source for what it does...
	recursion/.is if=indexrecursion,
	% Select a paper for the blank pages
	blank pages/.code={\@retep@bm@backmatter\pgfqkeys{/retep/paper}{#1}},
	% Pad pages with note paper
	pad pages/.code={\@retep@bm@finish\@retep@bm@pad{4}{#1}},
	pad pages multiple/.code 2 args={\@retep@bm@finish\@retep@bm@pad{#1}{#2}},
	% Back cover
	back cover/.code={\@retep@bm@finish{#1}},
}

% Renew \backmatter to handle our version
\renewcommand{\backmatter}[1][]{
	\pgfqkeys{/retep/book/back}{#1}
	\@retep@bm@finish% cleanup
}

%----------------------------------------------------------------------------------------
% Page numbering
%----------------------------------------------------------------------------------------

% Set page style of blank pages
% cleardoublepage handles normal pages inserted before going to a right hand page e.g. chapter, index etc
% default is plain, we'll use scrheadings
\KOMAoptions{cleardoublepage=scrheadings}

%----------------------------------------------------------------------------------------
