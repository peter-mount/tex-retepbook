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
\RequirePackage{pgfkeys}
\RequirePackage{pgffor}
\RequirePackage{retep-common}
\RequirePackage{retep}

%% tikz and default libraries
\RequirePackage{tikz}
\usetikzlibrary{math,graphs,shapes.misc,positioning,arrows.meta}

%%SUBSECTION Default modules
\RequirePackage{retep-color}
\RequirePackage{retep-part}
\RequirePackage{retep-appendix}
\RequirePackage{retep-index}
\RequirePackage{retep-nomencl}
\RequirePackage{retep-paper}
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

%% English quotes
\usepackage[english=british]{csquotes}

%% Table extensions
\RequirePackage{longtable}

%% numprint forced into English as it default to German otherwise
\usepackage{numprint}\npstyleenglish

%% Customise the TOCs and bibliography
\RequirePackage[disablepatch=caption]{tocbasic} % Required to customise the TOC

%%MINISEC Bibliography file
%% You need to add the bibliography file outside of the class, not in here as before.
%% This allows for different naming and alternate locations rather than hardcoding it in the class.
%%LISTING
%%%    % \addbibresource{main.bib}
%%END

%%MINISEC inclusions to the toc
%% Ensure we include the toc, list of figures tables and listings in the toc.
\setuptoc{toc}{totoc, nobabel}
\setuptoc{lof}{totoc, nobabel}
\setuptoc{lot}{totoc, nobabel}
\setuptoc{lol}{totoc, nobabel}

%% Set the levels in table of contents
\setcounter{tocdepth}{\subsectiontocdepth}

%%STOP
%%STOPMACRO
% These are deprecated
\newenvironment{@retep@book@content}[1]{%
	% group to save existing layout
	\begingroup%
	% save current clearpage then disable it so newgeometry doesn't start new page
	\let\@retep@book@origCP=\clearpage%
	\def\clearpage{}%
	%set the geometry
	#1%
	% restore textbackslash clearpage for content
	\def\clearpage{\@retep@book@origCP}%
}{%
	% Clear the current page - needed else left pages with longtable do not align
	\clearpage%
	% restore to original layout and settings
	\endgroup%
}

\newenvironment{margincontent}{%
	\begin{@retep@book@content}{\marginlayout}%
}{%
	\end{@retep@book@content}% End margincontent environment
}

\newenvironment{widecontent}{%
	\begin{@retep@book@content}{\widelayout}%
}{%
	\end{@retep@book@content}%
}
%%START

%%SECTION Chapter style
%%STOPMACRO
%%DEFMACRO \chapterstyleretep
%% Declare new document command for our chapter style
\DeclareDocumentCommand{\chapterstyleretep}{}{%
	%% Set the chapterformat
	\renewcommand*{\chapterformat}{%
		\mbox{\chapappifchapterprefix{\nobreakspace}\scalebox{2.85}{\thechapter\autodot}}%
	}%
	%% Set the lines format
	\renewcommand\chapterlinesformat[3]{\retepPagesChapterlinesformat{##1}{##2}{##3}}%
	%% Finally redeclare the section command
	\RedeclareSectionCommand[beforeskip=0cm,afterskip=10\vscale]{chapter}%
%	\setlength{\mtocshift}{-3.5\vscale}%
%%
}

%%CLEARPAGE
%%STOPMACRO
%%DEFMACRO \chapterstyleretepformat
%% This ensures we show the correct page headers and footers
\newcommand\chapterstyleretepformat[3]{%
%% Move down the page to make room for the chapter header
	\vspace{3.5\vscale}%
	\if@mainmatter%
		%% In the main matter so display the pretty chapter headings
		\if@twoside%
			%% Two sided document so handle the position based on which side it is
			\Ifthispageodd{%
				\pgfkeys{/retep/book/chapter/.cd,anchor={north east},type={margin},left={#3},right={#2},draw}%
			}{%
				\pgfkeys{/retep/book/chapter/.cd,anchor={north west},type={margin},left={#2},right={#3},draw}%
			}
		%% Single sided so show as the odd page
		\else%
			\pgfkeys{/retep/book/chapter/.cd,anchor={north east},type={margin},left={#3},right={#2},draw}%
		\fi%
	%% Not in the main matter so center on either type of page
	\else%
		\pgfkeys{/retep/book/chapter/.cd,anchor={north},type={center},left={#3},draw}%
	\fi%
%%
}

%%CLEARPAGE
%%STOPMACRO
%%DEFMACRO \setchapterstyle
%%SYNOPSIS
%% description Command to easily switch between chapter styles
%% syntax \setchapterstyle{style}
%% option {style} to select, one of ``plain'' or ``retep''
%%END
\DeclareDocumentCommand{\setchapterstyle}{m}{%
	\ifthenelse{\equal{plain}{#1}}{\chapterstyleplain}{}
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
	\RedeclareSectionCommand[beforeskip=0cm,afterskip=10\vscale]{chapter}%	\setlength{\mtocshift}{-1\vscale}
}

%%SUBSECTION Defaults

%% By default start with the plain style
\chapterstyleplain

%% Set default options regarding the table of contents
\PassOptionsToClass{toc=listof}{\@baseclass}
\PassOptionsToClass{toc=index}{\@baseclass}
\PassOptionsToClass{toc=bibliography}{\@baseclass}

%% Reset the sidenote counter at each chapter
\counterwithin*{sidenote}{chapter}

%%STOP
% TODO is this used anymore? It's defined here and overridden in retep-paper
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

%\graphicspath{{examples/documentation/images/}{images/}} % Paths in which to look for images

%% Make \LaTeX produce the files required to compile the glossary
%%REFMACRO \makeglossaries
\makeglossaries
%\input{glossary.tex} % Include the glossary definitions

%% Make \LaTeX produce the files required to compile the nomenclature
%%REFMACRO \makenomenclature
\makenomenclature

%%CLEARPAGE
%%SECTION Front matter
%% This generates the front matter including the TOC's.
%%
%% The list of Figures, Tables, Listings and Nomenclature will appear if their respective auxfile files exist.
%%
%% For the notation/nomenclature page you need to run the following to generate the .nls file
%% from the .nlo file LaTeX will generate on the first pass:
%%LISTING
%%%    makeindex main.nlo -s nomencl.ist -o main.nls
%%END

%% Save the original \textbackslash frontmatter command
\let\retep@fm@oldfrontmatter\frontmatter%

%%STOPMACRO
%%DEFMACRO \frontmatter
%%SYNOPSIS
%% description Configure and insert the books frontmatter
%%      syntax \frontmatter[config keys]
%%    optional {config keys} configuration of the frontmatter
%%         see Configuration \vref{key:retep:book:front}
%%END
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

%%DEFMACRO \@retep@fm@dedi
%% Handles defining the dedication from pgfkeys, including it in the TOC
\def\@retep@fm@dedi#1{%
	\dedication{\addcontentsline{toc}{chapter}{Dedication}{#1}}%
}

%%DEFMACRO \@retep@fm@frontmatter
%% Called from various locations to invoke the original frontmatter command but ensuring we only do this once.
%%
\gdef\@retep@fm@frontmatter{%
	%% ensure we run only once
	\gdef\@retep@fm@frontmatter{}
	%% Invoke the original frontmatter command
	\retep@fm@oldfrontmatter
	% Configure default setup for frontmatter pages
	\pagestyle{plain.scrheadings}
	\pagelayout{wide}
	\setchapterstyle{plain}
}

%%DEFMACRO \@retep@fm@frontcover
%%SYNOPSIS
%% description adds a front cover to the document which precedes any title pages
%%      syntax \frontcover{outer cover}{inner cover}
%%      option {outer cover} code to generate the outer cover
%%      option {inner cover} code to generate the inner cover
%%END
\def\@retep@fm@frontcover#1#2{
	%% ensure we run only once
	\gdef\@retep@fm@frontcover{}%
	%% Ensure frontmatter has started
	\@retep@fm@frontmatter
	\KOMAoptions{cleardoublepage=plain}
	%% Add the cover page. The titlepage environment is the one koma uses for maketitle's output.
	\begin{titlepage}%
	#1%
	%% The cover's verso (reverse). the page style is to ensure we do not show page numbers on this page
	\clearpage%
	\pagestyle{empty}%
	%% This ensures that if the verso page is blank then we have some invisible content which ensures we don't get a blank page
	\ifthenelse{\equal{}{#2}}{~}{#2}%
	\end{titlepage}%
}

%%DEFMACRO \@retep@fm@maketitle
%% make titles and configure chapters but only once
\gdef\@retep@fm@maketitle{%
	%% ensure we run only once
	\gdef\@retep@fm@maketitle{}%
	%% Ensure frontmatter has started
	\@retep@fm@frontmatter%
	%% Make the title.
	%% The 1 passed is the initial page number. We set that here incase we have included any cover pages. Those pages are unnumbered so, from a page numbering perspective the first page of maketitle is page 1.
	\maketitle[1]%
	%% Set our chapter style
	\setchapterstyle{retep}%
	%% Fix page number on chapter pages
	%%
	%% https://github.com/fmarotta/kaobook/issues/131\#issuecomment-825535103
	\renewcommand{\chapterpagestyle}{pagenum.scrheadings}%
}

%%DEFMACRO \@retep@fm@endIndex
%% Handle the toc's.
%%
%%%% Default end index, do nothing until startIndex is called
\gdef\@retep@fm@endIndex{}%
\gdef\@retep@fm@startIndex{%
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

%% Start the index, \eg toc, nomencl \etc, and ensure no blank pages until the end of the front matter.
%% This runs only once.
\gdef\@retep@fm@startIndex@a{
	%% ensure we run only once
	\gdef\@retep@fm@startIndex@a{}
	%% Ensure startIndex has run
	\@retep@fm@startIndex%
	% Forces pages to follow without blanks
	\let\cleardoublepage\clearpage%
}

%%DEFMACRO \@retep@fm@toc
%% TOC run only once
\gdef\@retep@fm@toc{%
	%% ensure we run only once
	\gdef\@retep@fm@toc{}
	%% Ensure startIndex has run
	\@retep@fm@startIndex
	\tableofcontents
}

%%DEFMACRO \@retep@fm@nom
%% Nomenclature runs just once
\gdef\@retep@fm@nom{%
	%% ensure we run only once
	\gdef\@retep@fm@nom{}
	%% Ensure startIndex has run but also ensure pages follow with no blanks
	\@retep@fm@startIndex@a
	\printnomenclature
}

%%CLEARPAGE
%%SUBSECTION Configuration keys
%%LABEL key:retep:book:front
%% These keys are used by \textbackslash frontmatter
%%VPAGEREF src:macro:def:frontmatter
%%

%%STOP
\pgfkeys{
%%START
	/retep/book/front/.cd,
	%%
	subject/.code={\subject{#1}},% Set the document's subject
	titlehead/.code={\titlehead{#1}},% Set the documents titlehead
	title/.code={\title{#1}},% Set the documents title
	subtitle/.code={\subtitle{#1}},% Set the documents subtitle
	author/.code={\author{#1}},% Set the documents author
	date/.code={\date{#1}},% Set the documents date
	publishers/.code={\publishers{#1}},% Set the documents publishers
	edition/.code={\edition{#1}},% Set the documents edition
	volume/.code={\volume{#1}},% Set the documents volume
	%%
	front cover/.code 2 args={\@retep@fm@frontcover{#1}{#2}},% Sets the documents front cover
	extratitle/.code={\@retep@fm@frontmatter\extratitle{#1}},% Set the documents extratitle page
	frontispiece/.code={\@retep@fm@frontmatter\frontispiece{#1}},% Set the documents frontispiece page
	lowertitleback/.code={\@retep@fm@frontmatter\lowertitleback{#1}},% Set the lower portion of the back of the title page
	uppertitleback/.code={\@retep@fm@frontmatter\uppertitleback{#1}},% Set the upper portion of the back of the title page
	dedication/.code={\@retep@fm@frontmatter\@retep@fm@dedi{#1}},% Set the dedication page and add it to the TOC
	%%
	%% These keys are action which are performed in the order they are defined in the configuration.
	%% If not declared then they are automatically issued in the default order.
	%%
	%% The normal order is: preface, toc, nomenclature
	preface/.code={\@retep@fm@maketitle\addPreface{Preface}{#1}},% Add a preface page with the title ``Preface''
	titled preface/.code 2 args={\@retep@fm@maketitle\addPreface{#1}{#2}},% Add a preface page with the specified title
	toc/.code={\@retep@fm@toc},% Include the toc at this point
	nomenclature/.code={\@retep@fm@nom},% Include the nomenclature at this point
	%%
	blank pages/.code={\pgfqkeys{/retep/paper}{#1}},% Select a paper for the blank pages in the front matter. This only takes effect from pages after the initial titles like preface, toc etc
	%%
	layout/.forward to=/retep/paper/layout,%% Define page layout during the frontmatter
%STOP
}
%%START

%%CLEARPAGE
%%SECTION Mainmatter
%%STOPMACRO
%%DEFMACRO \mainmatter
%%SYNOPSIS
%% description Configure the styles for the books mainmatter
%%      syntax \mainmatter[config keys]
%%    optional {config keys} configuration of the mainmatter
%%         see Configuration \vref{key:retep:book:main}
%%END

%% Save a link to the original \textbackslash mainmatter
\let\retep@oldmainmatter\mainmatter

%%
%% Redefine mainmatter to accept an optional parameter
\renewcommand{\mainmatter}[1][]{
	%% Run the original mainmatter command
	\retep@oldmainmatter%
	%% Initial page styles for mainmatter pages
	\pagestyle{scrheadings}
	\pagelayout{margin}
	\setchapterstyle{retep}
	%% Run any config from the optional parameter
	\pgfkeys{/retep/book/main/.cd,#1}%
}

%%CLEARPAGE
%%SUBSECTION Configuration Keys
%%LABEL key:retep:book:main
%% These are used by \textbackslash mainmatter
%%VPAGEREF src:macro:def:mainmatter
%%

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

%%CLEARPAGE
%%SECTION Backmatter
%% This generates the back matter including the LOx's and Indices.
%%
%% The list of Figures, Tables, Listings and Index will appear if their respective auxfile files exist.

%%STOPMACRO
%%DEFMACRO \backmatter
%%SYNOPSIS
%% description Configure the books backmatter
%%      syntax \backmatter[config keys]
%%    optional {config keys} configuration of the backmatter
%%         see Configuration \vref{key:retep:book:back}
%%END
%% Save the original command
\let\@retep@oldbackmatter\backmatter
%%
\renewcommand{\backmatter}[1][]{%
	\pgfkeys{/retep/book/back/.cd,#1}
	\@retep@bm@finish% cleanup
}

%%CLEARPAGE
%%STOPMACRO
%%DEFMACRO \@retep@bm@backmatter
%% Our implementation of \textbackslash backmatter
\gdef\@retep@bm@backmatter{%
	%% clear \textbackslash @retep@bm@backmatter so it will only run once
	\gdef\@retep@bm@backmatter{}%
	%% This inserts any appendices before the backmatter truely starts
	\@retep@appdx@insert%
	%% If we have inserted a part then we should do so for the backmatter
	\if@retep@part@included%
	\beginPart{title={\@retep@bm@part@title}}
	\fi%
	%% Add recursion index entry if enabled
	\ifindexrecursion\index{recursion|recursionindex}\fi%
	%% Run the original backmatter command
	\@retep@oldbackmatter%
	%%  Reset the bookmark depth
	\bookmarksetup{startatroot}%
	%% Set normal page style, our chapter style and wide layout
	\pagestyle{scrheadings}%
	\pagelayout{wide}
	\setchapterstyle{retep}
	%% Default paper
	\pgfqkeys{/retep/paper}{default}%
}

%%STOPMACRO
%%DEFMACRO \@retep@bm@start
%% starts the backmatter
%%
%%Initially does nothing until \textbackslash @retep@bm@start runs
\gdef\@retep@bm@end{}
%%
\gdef\@retep@bm@start{\@retep@bm@start@b}
%% implementation of starting the backmatter.
\gdef\@retep@bm@start@b{
	%% Ensure we run only once by clearing \textbackslash @retep@bm@start and define \textbackslash @retep@bm@end to end the backmatter.
	\gdef\@retep@bm@start{}
	%% End will, when run restore \textbackslash @retep@bm@start back to this macro.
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

%%DEFMACRO \@retep@bm@start@a
%% used by lof,lol etc to inhibit double pages once they start.
%% This ensures that the list-of pages start on the right/odd side but then do not show a blank page until they are all done.
\gdef\@retep@bm@start@a{
	%% Ensure we only run once
	\gdef\@retep@bm@start@a{}
	\@retep@bm@start
	%% see below but this forces pages to follow without blanks
	\let\cleardoublepage\clearpage%
}

%%DEFMACRO \@retep@bm@lof
% Show the List of Figures via \listoffigures just once. This ensures that if the LOF are in the frontmatter then they are not included in the backmatter.
\gdef\@retep@bm@lof{
	%% Ensure we only run once
	\gdef\@retep@bm@lof{}
	%% Disable double pages then generate the list
	\@retep@bm@start@a
	\listoffigures
}

%%DEFMACRO \@retep@bm@lol
% Show the List of Listings via \listoflstlistings just once, hence if in frontmatter then they are not included in the backmatter.
\gdef\@retep@bm@lol{
	%% Ensure we only run once
	\gdef\@retep@bm@lol{}
	%% Disable double pages then generate the list
	\@retep@bm@start@a
	\listoflstlistings
}

%%DEFMACRO \@retep@bm@lot
% Show the List of Tables via \listoftables just once, hence if in frontmatter then they are not included in the backmatter.
\gdef\@retep@bm@lot{
	%% Ensure we only run once
	\gdef\@retep@bm@lot{}
	%% Disable double pages then generate the list
	\@retep@bm@start@a
	\listoftables
}

%%DEFMACRO \@retep@bm@bib
%% handles the bibliography just once. If it was included in the frontmatter then it is not included in the backmatter.
\gdef\@retep@bm@bib{
	%% Ensure we only run once
	\gdef\@retep@bm@bib{}
	%% End the backmatter
	\@retep@bm@end
	% Prepend this text to the bibliography
	\defbibnote{bibnote}{Here are the references in citation order.\par\bigskip}%
	% Add the bibliography heading to the ToC, set the title of the bibliography and output the bibliography note
	\printbibliography[heading=bibintoc, title=Bibliography, prenote=bibnote]%
}

%%DEFMACRO \@retep@bm@glos
%% Generate the glossary just once. If it was included in the frontmatter then it is not included in the backmatter.
\gdef\@retep@bm@glos{
	%% Ensure we only run once
	\gdef\@retep@bm@glos{}
	%% End the backmatter
	\@retep@bm@end
	%% Set the style of the glossary (see https://en.wikibooks.org/wiki/LaTeX/Glossary for a reference)
	\setglossarystyle{listgroup}%
	%% Output the glossary, 'title' is the chapter heading for the glossary, toctitle is the table of contents heading
	\printglossary[title=Special Terms, toctitle=List of Terms]%
}

%%DEFMACRO \@retep@bm@index
%% Generate the index just once.
\gdef\@retep@bm@index{
	%% Ensure we only run once
	\gdef\@retep@bm@index{}
	%% End the backmatter
	\@retep@bm@end
	%% Output the index
	\pgfkeys{/retep/index/print index}
}

%%DEFMACRO \@retep@bm@finish
%% Finish the back matter, ensuring that the relevant components of the backmatter are included unless they have been issued in a custom order.
%%
%% The default order is: LOF, LOT, LOL, Bibliography, Glossary then Index
%% If any of these have already been run then they are ignored here but those not yet run will be handled now
\def\@retep@bm@finish{
	\@retep@bm@backmatter
	\@retep@bm@lof%		1 List of Figures
	\@retep@bm@lot%		2 List of Tables
	\@retep@bm@lol%		3 List of Listings
	\@retep@bm@bib%		4 Bibliography
	\@retep@bm@glos%	5 Glossary
	\@retep@bm@index%	6 Index(es)
}

%% pad to \#1 number of pages using style \#2
\def\@retep@bm@pad#1#2{\pgfkeys{/retep/paper/.cd,#2,pad pages multiple=#1}}

%%SUBSECTION Configuration Keys
%%LABEL key:retep:book:back
%% These are used by \textbackslash backmatter
%%VPAGEREF src:macro:def:backmatter
%%

%%%%STOP
\pgfkeys{
%%START
	/retep/book/back/.cd,
	%%
	layout/.forward to=/retep/paper/layout,% Page layout during the backmatter. If this is used then it must be the first key declared.
	%%
	part/show/.code={\@retep@part@includedtrue},% Preprend indices with a part. Implied if a part has already been added
	part/title/.estore in=\@retep@bm@part@title,% Set the title of the part generated
	part/title={Indices},% Default value of the part if shown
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
	recursion/.is if=indexrecursion,% If set includes a recursion index entry.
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

%%CLEARPAGE
%%SUBSECTION Recursion
%%STOPMACRO
%%DEFMACRO \recursionindex
%%SYNOPSIS
%% description Marks an index entry so that it recurses on itself, \eg it has the same page number as the index page it is on.
%%      syntax \index{recursion|recursionindex}
%%      option {page number} This takes a page number of where the index entry was defined but it is ignored here as it uses \thepage to get the page the entry is being placed on instead.
%%         see \backmatter \@retep@bm@backmatter recursion \vpageref{key:retep:book:back:recursion}
%%END
\newcommand\recursionindex[1]{\thepage}
%%POSTIT {Width=10cm,Pin=Scotch} In the first edition of the C reference manual there was an entry in the index for ``recursion'' which linked back to it's own index entry - hence it recursed.\\~\\ This was removed in subsequent editions when someone thought it was an error rather than an intentional entry.\\~\\This enables this easter egg to be reproduced in new books.

%%STARTMACRO
\newif\ifindexrecursion\indexrecursionfalse% Used in the backmatter to insert the default ``recursion'' index entry when this is set to true via the relevant configuration key.
%%STOPMACRO

%%CLEARPAGE
%%SECTION Defaults
%%
%% Set page style of blank pages in the book.
%% cleardoublepage handles normal pages inserted before going to a right hand page
%% \eg chapter, index \etc
%%
%%REFMACRO \KOMAoptions
\KOMAoptions{cleardoublepage=scrheadings}
