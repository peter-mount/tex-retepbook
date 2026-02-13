%% This is a book document class that generates two-sided books
%% on A5 paper.
%%SECTION Initialization
\NeedsTeXFormat{LaTeX2e}
\ProvidesClass{retepbook}[2025/04/21 v0.0.1 retepbook]
%% Declare the base class
\newcommand{\@baseclass}{scrbook} % Base class name
%%SUBSECTION Class Options
%% Set the default options
\PassOptionsToClass{a5paper}{\@baseclass}
\PassOptionsToClass{fontsize=10pt}{\@baseclass}
\PassOptionsToClass{twoside=true}{\@baseclass}
\PassOptionsToClass{numbers=noenddot}{\@baseclass}
\PassOptionsToClass{fontmethod=tex}{\@baseclass}
\PassOptionsToClass{titlepage=true}{\@baseclass}
\PassOptionsToClass{parskip=half}{\@baseclass}
\PassOptionsToClass{headings=optiontoheadandtoc}{\@baseclass}
%% Pass through any other options to the base class
\DeclareOption*{\PassOptionsToClass{\CurrentOption}{\@baseclass}}
%% Process the options
\ProcessOptions\relax
%% Load the base class
\LoadClass{\@baseclass}

%%MINISEC Load the code common to all classes
\RequirePackage{retep}
\RequirePackage{pgfkeys}
\RequirePackage{pgffor}

%% tikz and default libraries
\RequirePackage{tikz}
\usetikzlibrary{math,graphs,shapes.misc,positioning,arrows.meta}

%%SUBSECTION Default modules
\RequirePackage{retep-common}
\RequirePackage{retep-color}
\RequirePackage{retep-part}
\RequirePackage{retep-appendix}
\RequirePackage{retep-index}
\RequirePackage{retep-nomencl}
\RequirePackage{retep-paper}
\RequirePackage{retep-refs}
\RequirePackage{retep-listings}
\RequirePackage{retep-console}

%%SUBSECTION Initial config
%% Choose the language
\ifxetexorluatex
	\usepackage{polyglossia}
	\setmainlanguage{english}
\else
	\usepackage[english]{babel} % Load characters and hyphenation
\fi
\usepackage[english=british]{csquotes}	% English quotes
\usepackage{longtable}

%% numprint forced into English as it default to German otherwise
\usepackage{numprint}\npstyleenglish

%% Customise the TOCs and bibliography
\RequirePackage[disablepatch=caption]{tocbasic} % Required to customise the TOC

%%MINISEC Bibliography file
%% You need to add the bibliography file outside of the class, not in here as before.
%% This allows for different naming and alternate locations rather than hardcoding it in the class.
%% \begin{reteplstplain}
%%%    % \addbibresource{main.bib}
%% \end{reteplstplain}

%%MINISEC inclusions to the toc
%% Ensure we include the toc, list of figures tables and listings in the toc.
\setuptoc{toc}{totoc}
\setuptoc{lof}{totoc}
\setuptoc{lot}{totoc}
\setuptoc{lol}{totoc}

%% Set the levels in table of contents
\setcounter{tocdepth}{\subsectiontocdepth}

%%SECTION Page Layouts

%% Environment which can temporarily switch to an alternate layout without having to start a fresh page.
%%
%% see margincontent and widecontent
%%
%% Note:	This differs to the layout's as here we clear the page AFTER the content whilst
%%		the layouts clear the page before the content.
%%SUBSECTION @retep@book@content environment
%%REFENVIRONMENT @retep@book@content indexdefinition
%%STOPMACRO
\newenvironment{@retep@book@content}[1]{%
	%% group to save existing layout
	\begingroup%
	%% save current \textbackslash clearpage then disable it so newgeometry doesn't start new page
	\let\@retep@book@origCP=\clearpage%
	\def\clearpage{}%
	%%set the geometry
	#1%
	%% restore \textbackslash clearpage for content
	\def\clearpage{\@retep@book@origCP}%
}{%
	%% Clear the current page - needed else left pages with longtable do not align
	\clearpage%
	%% restore to original layout and settings
	\endgroup%
}

%%SUBSECTION margincontent environment
%% This is the primary layout of all books.
%% It consists of a page with the main content in the center and a margin on the outer
%% edge of the page where margin notes can be placed.
%%
%% This margin also allows the reader somewhere to write notes if the book is a textbook.
%%
%% Note: from the original kao layout, we had to reduce the margins by 1cm to give us a
%% bit more room for content with A5 paper.
%%
%% We were able to add 10mm to textwidth pushing the unchanged margin towards the outer
%% edge of the page.
%%
%%DEFMACRO \marginlayout
%%STOPMACRO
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

%%REFENVIRONMENT marginlayout indexdefinition
%%STARTMACRO
\def\margincontent{\@retep@book@content{\marginlayout}}% Start margincontent environment
\def\endmargincontent{\end@retep@book@content}% End margincontent environment

%%CLEARPAGE
%%SUBSECTION widelayout environment
%% This environment allows for content to use the full width of the page.
%% It's used for content like source code listings.
%% The down side is that there are no margins visible.
%%STOP
% Update widelayout to fix positioning of header/footer so they match the updated
% marginlayout changes.
%
% Here the original in kao set outer but not textwidth so here
% we don't set outer and set textwidth to a value that includes
% the textwidth+marginparsep+marginparwidth set in marginlayout so page numbers now match.
%
% outer=24.8 hscale,		% Removed as causes everything to indent
%%START
%%MACRODEF
\renewcommand{\widelayout}{%
	\newgeometry{
		top=27.4\vscale,
		bottom=27.4\vscale,
		inner=24.8\hscale,
		textwidth=170.9\hscale, % = 117 + 47.7 + 6.2 from marginlayout
		marginparsep=0mm,
		marginparwidth=0mm,
	}%
	\recalchead%
	\widelayouttrue%
}

%%REFENVIRONMENT widelayout indexdefinition
%%STARTMACRO
\def\widecontent{\@retep@book@content{\widelayout}}% Start widecontent environment
\def\endwidecontent{\end@retep@book@content}% End widecontent environment

%%ABORT

%%CLEARPAGE
%%SECTION Chapter style
%% Our chapter style based on The Kao style.
%%
%% This has minor changes so that the chapter titles are in the same place if the
%% page uses either of our updated marginlayout or widelayout.
%%
%% Note:
%% The \textbackslash if@mainmatter\textbackslash else\textbackslash fi
%% in here is so that the vertical rule that usually
%% separates the Chapter title from the Chapter Number is only shown if
%% the Chapter is in the mainmatter.
%%
%% As Chapter's have no numbers in the frontmatter or backmatter there's no
%% point in having that bit of styling and also, for some lists/indices it can
%% cover other content in the header.
%%
%% However, in either case, the Chapter's title is still rendered in the same
%% position so they are consistent across all three matter's.
%%
%% That said, in general, this chapterstyle should probably only be used in the mainmatter
%% and perhaps either we change stiles within the matter or get this style to handle
%% a different rendering on non-mainmatter pages?
%%
%%MINISEC \textbackslash chapterstyleretep
%% Declare new document command for our chapter style
\DeclareDocumentCommand{\chapterstyleretep}{}{%
	%%STOPMACRO
    \IfWideLayout{%
		%%SUBSECTION Wide layout
		%% Set the chapterformat
		%%REFMACRO \chapterformat
		\renewcommand*{\chapterformat}{%
			\mbox{\chapappifchapterprefix{\nobreakspace}\scalebox{2.85}{\thechapter\autodot}}%
		}%
		%% Set the lines format
		%%REFMACRO \chapterlinesformat
		\renewcommand\chapterlinesformat[3]{%
			\vspace{3.5\vscale}%
			\if@twoside%
				%%SUBSUBSECTION Two sided documents
				\Ifthispageodd{%
					%%MINISEC Odd/Right-hand side, normal location
					%%
					%% 117\textbackslash hscale replacing \textbackslash textwidth-6.2\textbackslash hscale
					%% else chapter title is too far right
					\smash{\makebox[0pt][l]{%
						\if@mainmatter%
							%% Rule when in mainmatter
							%% Chapter title
							\parbox[b]{117\hscale}{\flushright{##3}}%
							\makebox[6.2\hscale][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}%
							%% Chapter number
							\parbox[b]{47.7\hscale}{##2}%
							%%
						\else%
							%% Rule when not in mainmatter
							%% Chapter title
							\parbox[b]{170\hscale}{\centering{##3}}%
							%%
						\fi%
					}}%
				}{

%%ABORT
					%%CLEARPAGE
					%%MINISEC Even/Left-hand side, not used that often
					%%
					\smash{\makebox[\textwidth][r]{%
						%% Chapter number
						\parbox[b]{47.7\hscale + 6.2\hscale}{\flushright{##2}}%
						%% Chapter title
						\if@mainmatter
							%% Chapter title in mainmatter
							\parbox[b]{117\hscale}{\flushleft{##3}}%
							%%
						\else%
							%% Chapter title outside mainmatter
							\parbox[b]{170\hscale}{\centering{##3}}%
							%%
						\fi%
					}}%
				}
			\else%
				%%CLEARPAGE
				%%SUBSUBSECTION Single sided documents
				%% not used that often, shows the same as Odd pages above
				\smash{\makebox[0pt][l]{%
					\if@mainmatter
						%%MINISEC inside mainmatter
						%% Chapter title
						\parbox[b]{117\hscale}{\flushright{##3}}%
						%% Chapter number
						\parbox[b]{47.7\hscale}{##2}%
						%%
					\else%
						%%MINISEC outside mainmatter
						%% Chapter title
						\parbox[b]{170\hscale}{\centering{##3}}%
						%%
					\fi%
				}}%
			\fi%
		}%
	}{%
		%%SUBSECTION Margin layout
		%% Set the chapter format
		%%REFMACRO \chapterformat
		%%REFMACRO \chapterformat
		\renewcommand*{\chapterformat}{%
			\mbox{\chapappifchapterprefix{\nobreakspace}\scalebox{2.85}{\thechapter\autodot}}%
		}%
		%% Set the chapterlinesformat
		%%REFMACRO \chapterlinesformat
		\renewcommand\chapterlinesformat[3]{%
			%% Here param 2 is chapter number, param 3 title
			\vspace{3.5\vscale}%
			\if@twoside%
				%%SUBSUBSECTION Two sided documents
				\Ifthispageodd{%
					%%MINISEC Odd/Right-hand side, normal location
					\smash{\makebox[0pt][l]{%
						\if@mainmatter%
							%% Rule when in mainmatter
							%% Chapter title
							\parbox[b]{117\hscale}{\flushright{##3}}%
							\makebox[\marginparsep][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}%
							%% Chapter number
							\parbox[b]{\marginparwidth}{##2}%
							%%
						\else%
							%% Rule when not in mainmatter
							%%
							%% Chapter title
							\parbox[b]{170\hscale}{\flushright{##3}}%
							%%
						\fi%
					}}%
				}{
					%%CLEARPAGE
					%%MINISEC Even/Left-hand side, not used that often
					\smash{\makebox[\textwidth][r]{%
						\if@mainmatter%
							%% Rule when in mainmatter
							%% Chapter number
							\parbox[b]{\marginparwidth}{\flushright{##2}}%
							\makebox[\marginparsep][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}%
							%% Chapter title
							\parbox[b]{\textwidth}{\flushleft{##3}}%
							%%
						\else%
							%% Rule when not in mainmatter
							%% Chapter number
							\parbox[b]{170\hscale}{\flushright{##2}}%
							%%
						\fi%
					}}%
				}
			\else%
				%%CLEARPAGE
				%%SUBSUBSECTION Single sided documents
				%% not used that often, shows the same as Odd above
				\smash{\makebox[0pt][l]{%
					\if@mainmatter%
						%% Rule when in mainmatter
						%% Chapter title
						\parbox[b]{117\hscale}{\flushright{##3}}%
						\makebox[\marginparsep][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}%
						%% Chapter number
						\parbox[b]{\marginparwidth}{##2}%
						%%
					\else%
						%% Rule when not in mainmatter
						%% Chapter title
						\parbox[b]{170\hscale}{\flushright{##3}}%
						%%
					\fi%
				}}%
			\fi%
		}%
	}%
	%% Finally redeclare the section command
	%%REFMACRO \RedeclareSectionCommand
	\RedeclareSectionCommand[beforeskip=0cm,afterskip=10\vscale]{chapter}%
	\setlength{\mtocshift}{-3.5\vscale}%
}

%%STOPMACRO
%%DEFMACRO \setchapterstyle
%% Command to easily switch between chapter styles
\DeclareDocumentCommand{\setchapterstyle}{m}{%
	\ifthenelse{\equal{plain}{#1}}{\chapterstyleplain}{}
	\ifthenelse{\equal{bar}{#1}}{\chapterstylebar}{}
	\ifthenelse{\equal{lines}{#1}}{\chapterstylelines}{}
	\ifthenelse{\equal{retep}{#1}}{\chapterstyleretep}{}
}

%%STOPMACRO
%%DEFMACRO \chapterstyleplain
%% The default definition in KOMA script
\DeclareDocumentCommand{\chapterstyleplain}{}{%
	\renewcommand{\chapterlinesformat}[3]{%
		\@hangfrom{##2}{##3}}
	\renewcommand*{\chapterformat}{%
		\mbox{\chapappifchapterprefix{\nobreakspace}\thechapter%
		\autodot\IfUsePrefixLine{}{\enskip}}}
	\RedeclareSectionCommand[beforeskip=0cm,afterskip=10\vscale]{chapter}
	\setlength{\mtocshift}{-1\vscale}
}

%%STOPMACRO
%%DEFMACRO \chapterstylebar
% Grey bar
\DeclareDocumentCommand{\chapterstylebar}{}{%
	\renewcommand*{\chapterformat}{%
		\mbox{\chapappifchapterprefix{\nobreakspace}\thechapter%
		\autodot\IfUsePrefixLine{}{\enskip}}%
	}
	\renewcommand{\chapterlinesformat}[3]{%
		\begin{tikzpicture}[remember picture, overlay]
			\node[
				anchor=south west,
				xshift=\dimexpr - \hoffset - \oddsidemargin - 1in -1mm,%-30\textbackslash hscale,
				yshift=4.3mm,
				rectangle,
				fill=gray!20!white,
				fill opacity=0.8,
				inner ysep=5\vscale,
				inner xsep=\dimexpr \hoffset + \oddsidemargin + 1in,%30\textbackslash hscale,
				text opacity=1,
				text width=\paperwidth-40\hscale,
			]{\@hangfrom{##2}{##3}};
		\end{tikzpicture}
	}
	\RedeclareSectionCommand[beforeskip=-55\vscale,afterskip=6\vscale]{chapter}
	\setlength{\mtocshift}{-1\vscale}
}

%%STOPMACRO
%%DEFMACRO \hrulefill
\renewcommand{\hrulefill}[1][0.4pt]{%
	\leavevmode\leaders\hrule height #1\hfill\kern\z@%
}
%%STOPMACRO
%%DEFMACRO \chapterstylelines
\DeclareDocumentCommand{\chapterstylelines}{}{%
	\renewcommand*{\chapterformat}{%
		\chapappifchapterprefix{\nobreakspace}\scalebox{3.5}{\thechapter\autodot}%
	}%
	\renewcommand\chapterlinesformat[3]{%
		\leavevmode%
		\makebox[0pt][l]{%
			\makebox[\textwidth][l]{\hrulefill[1pt]##2}%
			\makebox[\marginparsep][l]{}%
			\makebox[\marginparwidth][l]{}%
		}\\
		\makebox[0pt][l]{%
			\makebox[\textwidth][l]{##3}%
			\makebox[\marginparsep][l]{}%
			\makebox[\marginparwidth][l]{}%
		}\\
		\makebox[0pt][l]{%
			\makebox[\textwidth+\marginparsep+\marginparwidth][l]{\hrulefill[1.1pt]}%
		}%
	}%
	\RedeclareSectionCommand[beforeskip=0cm,afterskip=10\vscale]{chapter}
	\setlength{\mtocshift}{-1\vscale}%
}

%%STOPMACRO
%%DEFMACRO \setchapterimage
%% Takes as input the image path and optionally the "beforeskip"
\DeclareDocumentCommand{\setchapterimage}{O{55\vscale} m}{%
	\setchapterpreamble[o]{%
		\vspace*{-27\vscale}\hspace*{\dimexpr - \hoffset - \oddsidemargin - 1in}%
		\includegraphics[width=\paperwidth,height=#1+27\vscale,keepaspectratio=false]{#2}%
	}%
	\chapterstylebar%
	% beforeskip=-(figure_height-top_margin)
	\RedeclareSectionCommand[beforeskip=-#1, afterskip=6\vscale]{chapter}%
	\setlength{\mtocshift}{0cm}%
}

%% By default start with the plain style
\chapterstyleplain

%% Set default options regarding the table of contents
\PassOptionsToClass{toc=listof}{\@baseclass}
\PassOptionsToClass{toc=index}{\@baseclass}
\PassOptionsToClass{toc=bibliography}{\@baseclass}

%% SECTION Numbering
%% Reset the sidenote counter at each chapter
\counterwithin*{sidenote}{chapter}

%%ABORT

%%STOP
%% TODO is this used anymore? It's defined here and overridden in retep-paper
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
%%START

%% Load mathematical packages for theorems and related environments
\usepackage[framed=true]{retep-kaotheorems}

%%STOP
%\graphicspath{{examples/documentation/images/}{images/}} % Paths in which to look for images

% Make LaTeX produce the files required to compile the index.
% options=-s index uses our index.ist file to configure how the index looks
%
% Note:	As we default to A5 then use a 2 column index - matches the style of book
%		we are going for from the 1980's and makes sense as there's not as much room
%		with A5 compared to A4 where 3 columns look better
%\makeindex[columns=2, title=Alphabetical Index, intoc, options=-s index]
%%START

%% Make LaTeX produce the files required to compile the glossary
%%REFMACRO \makeglossaries
\makeglossaries
%\input{glossary.tex} % Include the glossary definitions

% Make LaTeX produce the files required to compile the nomenclature
%%REFMACRO \makenomenclature
\makenomenclature

%% Reset sidenote counter at chapters
%\counterwithin*{sidenote}{chapter}

%%CLEARPAGE
%%SECTION Front matter
%% This generates the front matter including the TOC's.
%%
%% The list of Figures, Tables, Listings and Nomenclature will appear if their respective aux files exist.
%%
%% For the notation/nomenclature page you need to run the following to generate the .nls file
%% from the .nlo file LaTeX will generate on the first pass:
%% \begin{reteplstplain}
%%%    makeindex main.nlo -s nomencl.ist -o main.nls
%% \end{reteplstplain}

\def\@retep@fm@dedi#1{% Handles defining the dedication from pgfkeys, including it in the TOC
	\dedication{\addcontentsline{toc}{chapter}{Dedication}{#1}}%
}

\let\retep@fm@oldfrontmatter\frontmatter% Save the original \textbackslash frontmatter command
\gdef\@retep@fm@frontmatter{% Called from various locations to invoke the original frontmatter command but ensuring we only do this once.
	%% ensure we run only once
	\gdef\@retep@fm@frontmatter{}
	%% Invoke the original frontmatter command
	\retep@fm@oldfrontmatter
	% Configure default setup for frontmatter pages
	\pagestyle{plain.scrheadings}
	\pagelayout{wide}
	\setchapterstyle{plain}
}

\gdef\@retep@fm@maketitle{% make titles and configure chapters but only once
	%% ensure we run only once
	\gdef\@retep@fm@maketitle{}%
	%% Ensure frontmatter has started
	\@retep@fm@frontmatter%
	%% Make the title
	\maketitle%
	%% Set our chapter stye
	\chapterstyleretep%
	%% Fix page number on chapter pages
	%%
	%% https://github.com/fmarotta/kaobook/issues/131#issuecomment-825535103
	\renewcommand{\chapterpagestyle}{pagenum.scrheadings}%
}

\gdef\@retep@fm@endIndex{}% Default do nothing until startIndex is called
\gdef\@retep@fm@startIndex{% Handle the toc's.
	%% get endIndex to close this group but only once
	\gdef\@retep@fm@endIndex{
		%% ensure we run only once
		\gdef\@retep@fm@endIndex{}
		%% restore state
		\endgroup
	}
	%% ensure we run only once
	\gdef\@retep@fm@startIndex{}
	%% run maketitle if not yet run
	\@retep@fm@maketitle
	%% Local scope for the following commands
	\begingroup%
	%% Manually adjust the height of the ToC pages
	\setlength{\textheight}{230\hscale}%
	%%% Turn on compatibility mode for the etoc package
	\etocclasstocstyle% "toc display" as if etoc was not loaded
	\etocstandardlines % "toc lines as if etoc was not loaded
}

\gdef\@retep@fm@startIndex@a{% Start the index (eg toc, nomencl \etc) and ensure no blank pages until the end of the front matter. This runs only once.
	%% ensure we run only once
	\gdef\@retep@fm@startIndex@a{}
	%% Ensure startIndex has run
	\@retep@fm@startIndex%
	% Forces pages to follow without blanks
	\let\cleardoublepage\clearpage%
}

\gdef\@retep@fm@toc{% TOC run only once
	%% ensure we run only once
	\gdef\@retep@fm@toc{}
	%% Ensure startIndex has run
	\@retep@fm@startIndex
	\tableofcontents
}

\gdef\@retep@fm@nom{% Nomenclature runs just once
	%% ensure we run only once
	\gdef\@retep@fm@nom{}
	%% Ensure startIndex has run but also ensure pages follow with no blanks
	\@retep@fm@startIndex@a
	\printnomenclature
}

%%STOP
\pgfkeys{
%%START
	/retep/book/front/.cd,
	%%
	%%SUBSECTION Document settings
	%%
	subject/.code={\subject{#1}},
	titlehead/.code={\titlehead{#1}},
	title/.code={\title{#1}},
	subtitle/.code={\subtitle{#1}},
	author/.code={\author{#1}},
	date/.code={\date{#1}},
	publishers/.code={\publishers{#1}},
	edition/.code={\edition{#1}},
	volume/.code={\volume{#1}},
	%%
	%%SUBSECTION Front matter handlers
	%%
	extratitle/.code={\@retep@fm@frontmatter\extratitle{#1}},
	frontispiece/.code={\@retep@fm@frontmatter\frontispiece{#1}},
	lowertitleback/.code={\@retep@fm@frontmatter\lowertitleback{#1}},
	uppertitleback/.code={\@retep@fm@frontmatter\uppertitleback{#1}},
	dedication/.code={\@retep@fm@frontmatter\@retep@fm@dedi{#1}},
	preface/.code={\@retep@fm@maketitle\addPreface{Preface}{#1}},
	titled preface/.code 2 args={\@retep@fm@maketitle\addPreface{#1}{#2}},
	%%
	%%SUBSECTION Front matter toc entries
	%%
	toc/.code={\@retep@fm@toc},% Include the toc at this point
	%%
	nomenclature/.code={\@retep@fm@nom},% Include the nomenclature at this point
	%%
	%%SUBSECTION Miscelaneous
	%%
	blank pages/.code={\pgfqkeys{/retep/paper}{#1}},% Select a paper for the blank pages
	%%
	layout/.forward to=/retep/paper/layout,%% Define page layout during the frontmatter
}

%%MINISEC Frontmatter
%% renew \textbackslash frontmatter to run our version
\renewcommand{\frontmatter}[1][]{%
	%% Configure the front matter keys
	\pgfqkeys{/retep/book/front}{#1}%
	%% Ensure that frontmatter and maketitle run if they havent yet
	\@retep@fm@frontmatter%
	\@retep@fm@maketitle%
	%% Output the table of contents if not yet done
	\@retep@fm@toc%
	%% End the group created by toc or any other toc entries
	\@retep@fm@endIndex%
}

%%SECTION Mainmatter
%% This ensures we have our specific styles configured before the content

%%STOP
\pgfkeys{
	%%START
	/retep/book/main/.cd,
	%%
	blank pages/.code={\pgfqkeys{/retep/paper}{#1}},% Paper style to show on blank pages
	%%
	copy to part reverse/.forward to=/retep/paper/copy to part reverse,% Sets the reverse
	%%
	layout/.forward to=/retep/paper/layout,% Page layout during the mainmatter
	%%STOP
}
%%START

\let\retep@oldmainmatter\mainmatter% Save a link to the original \textbackslash mainmatter

%%MINISEC \textbackslash mainmatter
%% Redefine mainmatter to accept an optional parameter
\renewcommand{\mainmatter}[1][]{
	%% Run the original mainmatter command
	\retep@oldmainmatter%
	%% Initial page styles for mainmatter pages
	\pagestyle{scrheadings}
	\pagelayout{margin}
	\setchapterstyle{retep}
	%% Change chapter style
	\chapterstyleretep%
	%% Run any config from the optional parameter
	\pgfqkeys{/retep/book/main}{#1}%
}

%%SECTION Backmatter
%% This generates the back matter including the LOx's and Indices.
%%
%% The list of Figures, Tables, Listings and Index will appear if their respective aux files exist.

\newif\ifindexrecursion\indexrecursionfalse% Undocumented, figure it out in the source ;-)

\gdef\@retep@bm@end{}% ends the backmatter. Initially does nothing until \textbackslash @retep@bm@start runs
\gdef\@retep@bm@start{\@retep@bm@start@b}% starts the backmatter
\gdef\@retep@bm@start@b{% implementation of starting the backmatter
	%% Ensure we run only once by clearing \textbackslash @retep@bm@start
	%% and define \textbackslash @retep@bm@end to end the backmatter
	\gdef\@retep@bm@start{}
	\gdef\@retep@bm@end{
		%% Ensure end runs just once
		\gdef\@retep@bm@end{}
		%% clean up
		\endgroup
		%% Restore \textbackslash @retep@bm@start so it can run again
		\gdef\@retep@bm@start{\@retep@bm@start@b}
	}
	%% Local scope for the following commands. This ends when \textbackslash @retep@bm@end is run
	\begingroup%
	%% Define the style for the TOC, LOF, and LOT
	%% Manually adjust the height of the ToC pages
	\setlength{\textheight}{230\hscale}%
	%% Turn on compatibility mode for the etoc package
	\etocstandarddisplaystyle % "toc display" as if etoc was not loaded
	\etocstandardlines % "toc lines as if etoc was not loaded
}

\gdef\@retep@bm@start@a{% used by lof,lol etc to inhibit double pages
	%% Ensure we only run once
	\gdef\@retep@bm@start@a{}
	\@retep@bm@start
	%% see below but this forces pages to follow without blanks
	\let\cleardoublepage\clearpage%
}

%%STOPMACRO
%%DEFMACRO \@retep@bm@backmatter
%% Our implementation of \textbackslash backmatter which we will override later in this file
\let\@retep@oldbackmatter\backmatter% store old command
\gdef\@retep@bm@backmatter{%
	%% clear \textbackslash @retep@bm@backmatter so it will only run once
	\gdef\@retep@bm@backmatter{}%
	%% This inserts any appendices before the backmatter truely starts
	\@retep@appdx@insert%
	%% recursion, see the index entry for recursion in the first edition of the
	%% C reference manual on what it does
	%% Must be on last page of content before backmatter starts
	\ifindexrecursion\newcommand\recursionindex[1]{\thepage}\index{recursion|recursionindex}\fi%
	%% Run the original command
	\@retep@oldbackmatter%
	%%  Reset the bookmark depth
	\bookmarksetup{startatroot}%
	%% Set normal page style
	\pagestyle{scrheadings}%
	\chapterstyleretep%
	%% Default paper
	\pgfqkeys{/retep/paper}{default}%
}

% \@retep@bm@lof runs \listoffigures just once, hence if in frontmatter then
% it is not included in the backmatter.
\gdef\@retep@bm@lof{
	%% Ensure we only run once
	\gdef\@retep@bm@lof{}
	%% Disable double pages then generate the list
	\@retep@bm@start@a
	\listoffigures
}

% \@retep@bm@lol runs \listoflstlistings just once, hence if in frontmatter then
% it is not included in the backmatter.
\gdef\@retep@bm@lol{
	%% Ensure we only run once
	\gdef\@retep@bm@lol{}
	%% Disable double pages then generate the list
	\@retep@bm@start@a
	\listoflstlistings
}

\gdef\@retep@bm@lot{% handles the list of tables just once. If it was included in the frontmatter then it is not included in the backmatter.
	%% Ensure we only run once
	\gdef\@retep@bm@lot{}
	%% Disable double pages then generate the list
	\@retep@bm@start@a
	\listoftables
}

\gdef\@retep@bm@bib{% handles the bibliography just once. If it was included in the frontmatter then it is not included in the backmatter.
	%% Ensure we only run once
	\gdef\@retep@bm@bib{}
	%% End the backmatter
	\@retep@bm@end
	% Prepend this text to the bibliography
	\defbibnote{bibnote}{Here are the references in citation order.\par\bigskip}%
	% Add the bibliography heading to the ToC, set the title of the bibliography and output the bibliography note
	\printbibliography[heading=bibintoc, title=Bibliography, prenote=bibnote]%
}

\gdef\@retep@bm@glos{% Generate the glossary just once. If it was included in the frontmatter then it is not included in the backmatter.
	%% Ensure we only run once
	\gdef\@retep@bm@glos{}
	%% End the backmatter
	\@retep@bm@end
	%% Set the style of the glossary (see https://en.wikibooks.org/wiki/LaTeX/Glossary for a reference)
	\setglossarystyle{listgroup}%
	%% Output the glossary, 'title' is the chapter heading for the glossary, toctitle is the table of contents heading
	\printglossary[title=Special Terms, toctitle=List of Terms]%
}

\gdef\@retep@bm@index{% Generate the index just once.
	%% Ensure we only run once
	\gdef\@retep@bm@index{}
	%% End the backmatter
	\@retep@bm@end
	%% Output the index
	\pgfkeys{/retep/index/print index}
}

\def\@retep@bm@finish{% Finish the back matter
	%% Incase none got run, run the defaults
	\@retep@bm@backmatter
	%% This is the default order. If any of these have already been run then
	%% they are ignored here but those not yet run will be handled now
	%%
	\@retep@bm@lof%		1 List of Figures
	\@retep@bm@lot%		2 List of Tables
	\@retep@bm@lol%		3 List of Listings
	\@retep@bm@bib%		4 Bibliography
	\@retep@bm@glos%	5 Glossary
	\@retep@bm@index%	6 Index(es)
}
%% This ensures that anything that's not been rendered already is done so utilising the default order
%% of the backmatter.
%% This is run in a couple of places to ensure we keep things in the correct order

\def\@retep@bm@pad#1#2{\pgfqkeys{/retep/paper}{#2,pad pages multiple=#1}}% pad to \#1 number of pages using style \#2

%%STOP
\pgfkeys{
%%START
	/retep/book/back/.cd,
	%%
	layout/.forward to=/retep/paper/layout,% Page layout during the backmatter. If this is used then it must be the first key declared.
	%%
	lof/.code={\@retep@bm@lof},% Include list of Figures at the point this is called instead of the default position in the backmatter
	%%
	lol/.code={\@retep@bm@lol},% Include list of Listings at the point this is called instead of the default position in the backmatter
	%%
	lot/.code={\@retep@bm@lot},% Include list of Tables at the point this is called instead of the default position in the backmatter
	%%
	bibliography/.code={\@retep@bm@bib},% Include Bibliography at the point this is called instead of the default position in the backmatter
	bib/.forward to=/retep/book/back/bibliography,
	%%
	glossary/.code={\@retep@bm@gloss},% Include Glossary at the point this is called instead of the default position in the backmatter
	glos/.forward to=/retep/book/back/glossary,
	%%
	index/.code={\@retep@bm@index},% Include Indices at the point this is called instead of the default position in the backmatter
	%%
	recursion/.is if=indexrecursion,% Lets leave this one undocumented.
	%% Look at the source for what it does\dots
	%%
	blank pages/.code={\@retep@bm@backmatter\pgfqkeys{/retep/paper}{#1}},% Select a paper for the blank pages
	%%
	pad pages/.code={\@retep@bm@finish\@retep@bm@pad{4}{#1}},% Pad pages with note paper
	%% This will pad the document with $1\dots4$ pages ensuring that the final total page count of the document is a multiple of 4.
	%%
	%% This ensures that, when printed in booklet format we use every physical page.
	%% \eg 4 A5 pages fit on one physical A4 sheet of paper.
	%%
	pad pages multiple/.code 2 args={\@retep@bm@finish\@retep@bm@pad{#1}{#2}},% Pad to customisable number of pages
	%% The first argument is the number of pages.
	%% This should be a multiple of $4$ for this to be useful.
	%%
	back cover/.code={\@retep@bm@finish{#1}},% Back cover \TeX code
%%STOP
}
%%START

%%MINISEC \textbackslash backmatter
%% This replaces the original \textbackslash backmatter macro with it handling our options before running itself.
\renewcommand{\backmatter}[1][]{%
	\pgfqkeys{/retep/book/back}{#1}
	\@retep@bm@finish% cleanup
}

%%
%% Set page style of blank pages
%% cleardoublepage handles normal pages inserted before going to a right hand page
%% \eg chapter, index \etc
%%
%%REFMACRO \KOMAoptions
\KOMAoptions{cleardoublepage=scrheadings}
