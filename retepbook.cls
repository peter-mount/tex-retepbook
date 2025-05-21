%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%
% retepbook
% LaTeX Class
% Version 0.0.1 (2025/04/21)
%
% Authors:
% Peter T Mount (peter@retep.org.uk)
%
%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%

\NeedsTeXFormat{LaTeX2e}
\ProvidesClass{retepbook}[2025/04/21 v0.0.1 retepbook]
\newcommand{\retepbook@baseclass}{retep-kaobook}

%----------------------------------------------------------------------------------------
% Document structure:
%
% \begin{document}
	%	\frontmatter			% The books frontmatter content including TOC's etc
	%	% optional content before mainmatter can go here, will go after the TOC's
	%	\mainmatter				% The start of the main book content
	%	\setchapterstyle{kao}	% Choose the default chapter heading style
	%	% books content goes here
	%	\backmatter				% End of the books content, generates the indices etc
	% \end{document}
%
%----------------------------------------------------------------------------------------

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
\RequirePackage{retep-common}		% Common support
\RequirePackage{retep-paper}		% Common support
\RequirePackage{retep-refs}			% References
\RequirePackage{retep-listings}		% Generic listings
\RequirePackage{retep-console}		% Console listings

%\usepackage[osf]{newpxtext} % osf for text, not math
%\usepackage{cabin} % sans serif
%\usepackage[varqu,varl]{inconsolata} % sans serif typewriter
%\usepackage[bigdelims,vvarbb]{newpxmath} % bb from STIX
%\usepackage[cal=boondoxo]{mathalfa} % mathcal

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

%----------------------------------------------------------------------------------------
\addbibresource{main.bib} % Bibliography file

%----------------------------------------------------------------------------------------
%	TOC, LOF & LOT
%----------------------------------------------------------------------------------------
\RequirePackage{tocbasic} % Required to customise the TOC
% Show an entry for the TOC's in the TOC
\setuptoc{toc}{totoc}
\setuptoc{lof}{totoc}
\setuptoc{lot}{totoc}
\setuptoc{lol}{totoc}

% Choose the levels in table of contents
\setcounter{tocdepth}{\subsectiontocdepth}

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
	\renewcommand*{\chapterformat}{%
		\mbox{\chapappifchapterprefix{\nobreakspace}\scalebox{2.85}{\thechapter\autodot}}%
	}%
	\renewcommand\chapterlinesformat[3]{%
		\vspace{3.5\vscale}%
		\if@twoside%
		\Ifthispageodd{%
			\smash{\makebox[0pt][l]{% 117\hscale replacing \textwidth-6.2\hscale else chapter title is too far right
					\parbox[b]{117\hscale}{\flushright{##3}}%
					\if@mainmatter\makebox[6.2\hscale][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}\else\fi%
					\parbox[b]{47.7\hscale}{##2}%
			}}%
		}{
			\smash{\makebox[\textwidth][r]{% removed +6.2\hscale to fit on left
					\parbox[b]{47.7\hscale + 6.2\hscale}{\flushright{##2}}%
					\if@mainmatter\makebox[6.2\hscale][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}\else\fi%
					\parbox[b]{117\hscale}{\flushleft{##3}}%
			}}%
		}
		\else%
		\smash{\makebox[0pt][l]{%
				\parbox[b]{117\hscale\hscale}{\flushright{##3}}%
				\if@mainmatter\makebox[6.2\hscale][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}\else\fi%
				\parbox[b]{47.7\hscale}{##2}%
		}}%
		\fi%
	}%
}{%
	\renewcommand*{\chapterformat}{%
		\mbox{\chapappifchapterprefix{\nobreakspace}\scalebox{2.85}{\thechapter\autodot}}%
	}%
	\renewcommand\chapterlinesformat[3]{%
		\vspace{3.5\vscale}%
		\if@twoside%
		\Ifthispageodd{%
			\smash{\makebox[0pt][l]{%
					\parbox[b]{\textwidth}{\flushright{##3}}%
					\if@mainmatter\makebox[\marginparsep][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}\else\fi%
					\parbox[b]{\marginparwidth}{##2}%
			}}%
		}{
			\smash{\makebox[\textwidth][r]{%
					\parbox[b]{\marginparwidth}{\flushright{##2}}%
					\if@mainmatter\makebox[\marginparsep][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}\else\fi%
					\parbox[b]{\textwidth}{\flushleft{##3}}%
			}}%
		}
		\else%
		\smash{\makebox[0pt][l]{%
				\parbox[b]{\textwidth}{\flushright{##3}}%
				\if@mainmatter\makebox[\marginparsep][c]{\rule[-2\vscale]{1pt}{27.4\vscale+\f@size mm}}\else\fi%
				\parbox[b]{\marginparwidth}{##2}%
		}}%
		\fi%
	}%
}%
\RedeclareSectionCommand[beforeskip=0cm,afterskip=10\vscale]{chapter}%
\setlength{\mtocshift}{-3.5\vscale}%
}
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
\makeindex[columns=2, title=Alphabetical Index, intoc, options=-s index]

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
% If the following files exist then they are included at the correct positions:
%
% frontmatter.tex		Should exist, contains the document's title, subtitle, auther etc
%
% titlepage.tex			Optional, title page at the very start of the document,
%						usually a pretty cover page.
%						Alternatively retep-covers hooks in without the need of this file.
%
% copyright.tex			Copyright text on lower left of page after the title page
%
% dedication.tex		Optional dedication page
%
% preface.tex			Optional preface, shows as a normal chapter
%
%
% The list of Figures, Tables, Listings and Nomenclature will appear if their respective
% aux files exist.
%
% For the notation/nomenclature page you need to run the following to generate the .nls file
% from the .nlo file LaTeX will generate on the first pass:
%
%	makeindex main.nlo -s nomencl.ist -o main.nls
%----------------------------------------------------------------------------------------

\def\@retep@fm@dedi#1{\dedication{\addcontentsline{toc}{chapter}{Dedication}{#1}}}
\def\@retep@fm@preface#1{#1}

% Same but for the original \frontmatter
\let\retep@fm@oldfrontmatter\frontmatter % Store the old command
\gdef\@retep@fm@frontmatter{
	\gdef\@retep@fm@frontmatter{}
	\retep@fm@oldfrontmatter
}

% \@retep@fm@maketitle make titles and configure chapters but only once
\gdef\@retep@fm@maketitle{%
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
\gdef\@retep@fm@endIndex{}
\gdef\@retep@fm@startIndex{
	% get endIndex to close this group but only once
	\gdef\@retep@fm@endIndex{
		\gdef\@retep@fm@endIndex{}
		\endgroup
	}
	\gdef\@retep@fm@startIndex{}
	\@retep@fm@maketitle
	\begingroup % Local scope for the following commands
	% Define the style for the TOC, LOF, and LOT
	%\setstretch{1} % Uncomment to modify line spacing in the ToC
	%\hypersetup{linkcolor=blue} % Uncomment to set the colour of links in the ToC
	% Manually adjust the height of the ToC pages
	\setlength{\textheight}{230\hscale}%
	% Turn on compatibility mode for the etoc package
	\etocstandarddisplaystyle % "toc display" as if etoc was not loaded
	\etocstandardlines % "toc lines as if etoc was not loaded
}
\gdef\@retep@fm@startIndex@a{
	\gdef\@retep@fm@startIndex@a{}
	\@retep@fm@startIndex%
	% Forces pages to follow without blanks
	\let\cleardoublepage\clearpage%
}

% TOC run only once
\gdef\@retep@fm@toc{
	\gdef\@retep@fm@toc{}
	\@retep@fm@startIndex
	\tableofcontents
}
% Same for nomenclature
\gdef\@retep@fm@nom{
	\gdef\@retep@fm@nom{}
	\@retep@fm@startIndex@a
	\printnomenclature
}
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
	preface/.code={\@retep@fm@maketitle\@retep@fm@preface{#1}},
	% Front matter index handlers
	toc/.code={\@retep@fm@toc},
	nomenclature/.code={\@retep@fm@nom},
	nomenclature/name/.code={\@retep@fm@nom@name{#1}},
	nomenclature/preamble/.code={\@retep@fm@nom@preamble{#1}},
	nomenclature/label width/.code={\@retep@fm@nom@labelWidth{#1}},
	% Select a paper for the blank pages
	blank pages/.code={\pgfqkeys{/retep/paper}{#1}},
}

% Setup default config AFTER we have defined the keys
\pgfkeys{/retep/book/front/.cd,
	nomenclature/name={Notation},
	nomenclature/preamble={The next list describes the symbols that will be later used within the body of the book.},
	nomenclature/label width={2cm},
}

\renewcommand{\frontmatter}[1]{%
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
\let\retep@oldmainmatter\mainmatter
\renewcommand{\mainmatter}{
	\retep@oldmainmatter% run old command
	\chapterstyleretep%
}

%----------------------------------------------------------------------------------------
% backmatter
%
% This will generate the following in this order:
%
% Bibliography
%
% Glossary
%
% Index
%
% Back cover if backcover.tex exists
%----------------------------------------------------------------------------------------
\let\retep@oldbackmatter\backmatter% store old command
\renewcommand{\backmatter}{
	\retep@oldbackmatter
	\pagestyle{scrheadings}
	\chapterstyleretep% Choose the default chapter heading style
	%----------------------------------------------------------------------------------------
	% Page number on chapter pages
	% https://github.com/fmarotta/kaobook/issues/131#issuecomment-825535103
	%----------------------------------------------------------------------------------------
	%\renewcommand{\chapterpagestyle}{pagenum.scrheadings}%
	%\setchapterstyle{plain} % Output plain chapters from this point onwards
	%----------------------------------------------------------------------------------------
	% Now the TOC, list of figures/tables
	\begingroup % Local scope for the following commands
	% Define the style for the TOC, LOF, and LOT
	%\setstretch{1} % Uncomment to modify line spacing in the ToC
	%\hypersetup{linkcolor=blue} % Uncomment to set the colour of links in the ToC
	% Manually adjust the height of the ToC pages
	\setlength{\textheight}{230\hscale}%
	% Turn on compatibility mode for the etoc package
	\etocstandarddisplaystyle % "toc display" as if etoc was not loaded
	\etocstandardlines % "toc lines as if etoc was not loaded
	%-------------------------------------------------------------------
	% see below but this forces pages to follow without blanks
	\let\cleardoublepage\clearpage%
	%
	% LOF, LOT and LOL are now in the back matter
	% Output the list of figures
	\listoffigures%
	% Output the list of tables
	\listoftables%
	% Output the list of listings
	\listoflstlistings%
	%
	\endgroup%
	%----------------------------------------------------------------------------------------
	%	BIBLIOGRAPHY
	%----------------------------------------------------------------------------------------
	%	
	% The bibliography needs to be compiled with biber using your LaTeX editor, or on the command line with 'biber main' from the template directory
	%
	% Prepend this text to the bibliography
	\defbibnote{bibnote}{Here are the references in citation order.\par\bigskip}%
	% Add the bibliography heading to the ToC, set the title of the bibliography and output the bibliography note
	\printbibliography[heading=bibintoc, title=Bibliography, prenote=bibnote]%
	%----------------------------------------------------------------------------------------
	%	GLOSSARY
	%----------------------------------------------------------------------------------------
	% The glossary needs to be compiled on the command line with 'makeglossaries main' from the template directory
	%
	% Set the style of the glossary (see https://en.wikibooks.org/wiki/LaTeX/Glossary for a reference)
	\setglossarystyle{listgroup}%
	% Output the glossary, 'title' is the chapter heading for the glossary, toctitle is the table of contents heading
	\printglossary[title=Special Terms, toctitle=List of Terms]%
	%
	%----------------------------------------------------------------------------------------
	%	INDEX
	%----------------------------------------------------------------------------------------
	% The index needs to be compiled on the command line with 'makeindex main' from the template directory
	\indexprologue{Entries in \retep@indexdefformat{\color{\retep@indexdefcolor}\retep@indexdefkey} show where an entry is defined.}
	\printindex % Output the index
	%----------------------------------------------------------------------------------------
	%	BACK COVER in backcover.tex
	%----------------------------------------------------------------------------------------
	\IfFileExists{backcover.tex}{\input{backcover.tex}}{}
}

%----------------------------------------------------------------------------------------
% Page numbering
%----------------------------------------------------------------------------------------

% Set page style of blank pages
% cleardoublepage handles normal pages inserted before going to a right hand page e.g. chapter, index etc
% default is plain, we'll use scrheadings
\KOMAoptions{cleardoublepage=scrheadings}
