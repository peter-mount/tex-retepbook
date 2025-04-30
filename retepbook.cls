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
\newcommand{\retepbook@baseclass}{kaobook}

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

\RequirePackage{retep}			% Load the code common to all classes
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

% Load the bibliography package
\usepackage{kaobiblio}

% Reduce margins by 1cm to give us a bit more room for content with A5 paper
\renewcommand{\marginlayout}{%
	\newgeometry{
		top=27.4\vscale,
		bottom=27.4\vscale,
		inner=24.8\hscale,
		textwidth=117\hscale, % was 107
		marginparsep=6.2\hscale,
		marginparwidth=37.7\hscale, % was 47.7
	}%
	\recalchead%
	\widelayoutfalse%
}

% Change the ordering so it's title, author (year)
\renewcommand{\formatmargincitation}[1]{% The parameter is a single citation key
	\parencite{#1}: \citefield{#1}[emph]{title}, \citeauthor*{#1} (\iffieldundef{year}{\bibsstring{nodate}}{\printfield{year}})%
}
\renewcommand{\formatmarginsupercitation}[1]{% The parameter is a single citation key
	\supercite{#1} \citefield{#1}[emph]{title}, \citeauthor*{#1} (\iffieldundef{year}{\bibsstring{nodate}}{\printfield{year}})%
}
\addbibresource{main.bib} % Bibliography file

% Load mathematical packages for theorems and related environments
\usepackage[framed=true]{kaotheorems}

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
% default titlepage if titlepage.tex exists
\newcommand{\retep@titlepage}{%
	% titlepage.tex if present is the extratitle shown at the very start of the document, before the title page
	\IfFileExists{./titlepage.tex}{\extratitle{\input{./titlepage.tex}}}{}%
}
% frontispiece goes behind the title page aka extratitle
\newcommand{\retep@frontispiece}{%
	\IfFileExists{./frontispiece.tex}{\frontispiece{\input{./frontispiece.tex}}}{}%
}

\let\retep@oldfrontmatter\frontmatter % Store the old command
\renewcommand{\frontmatter}{%
	\IfFileExists{./metadata.tex}{\input{./metadata.tex}}{}%
	% frontmatter.text should hold the title page details
	\IfFileExists{./frontmatter.tex}{\input{./frontmatter}}{}%
	% run old frontmatter command, Denotes the start of the pre-document content, uses roman numerals
	\retep@oldfrontmatter%
	% Title page generation, either by file or override
	\retep@titlepage\retep@frontispiece%
	% copyright.tex the copyright page
	\IfFileExists{./copyright.tex}{%
		\uppertitleback{\@titlehead} % Header
		\lowertitleback{\input{./copyright.tex}}% Copyright at bottom of page
	}{}%
	% dedication.tex the dedication page
	\IfFileExists{./dedication.tex}{\dedication{\input{./dedication.tex}}}{}%
	% Output all pages to this point
	\maketitle%
	% Default chapter heading style
	\setchapterstyle{kao}%
	%----------------------------------------------------------------------------------------
	% Page number on chapter pages
	% https://github.com/fmarotta/kaobook/issues/131#issuecomment-825535103
	%----------------------------------------------------------------------------------------
	\renewcommand{\chapterpagestyle}{pagenum.scrheadings}%
	% Optional preface is next
	\IfFileExists{./preface.tex}{\input{./preface.tex}}{}%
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
	% Output the table of contents
	\tableofcontents%
	%-------------------------------------------------------------------
	% see below but this forces pages to follow without blanks
	\let\cleardoublepage\clearpage%
	%\addcontentsline{toc}{chapter}{\listfigurename}
	% Output the list of figures
	\IfFileExists{\jobname.lof}{\listoffigures}{}%
	%\addcontentsline{toc}{chapter}{\listtablename}
	% Output the list of tables
	\IfFileExists{\jobname.lot}{\listoftables}{}%
	% Output the list of listings
 	\IfFileExists{\jobname.lol}{\listoflstlistings}{}%
	%-------------------------------------------------------------------
	% Nomenclature if the .nls file exists
	%
	% I prefer the nomenclature to be at the start of the books
	%
	% The nomenclature needs to be compiled on the command line with:
	%	makeindex main.nlo -s nomencl.ist -o main.nls
	% from the template directory
	%
	%\nomenclature{$c$}{Speed of light in a vacuum inertial frame}
	%\nomenclature{$h$}{Planck constant}
	% Rename the default 'Nomenclature'
	\renewcommand{\nomname}{Notation}%
	% Prepend this text to the nomenclature
	\renewcommand{\nompreamble}{The next list describes the symbols that will be later used within the body of the book.}%
	% This defaults to 1cm for the symbols but we need more room so double it
	\renewcommand{\nomlabelwidth}{2cm}%
	\printnomenclature%
	%
	\endgroup%
}

%----------------------------------------------------------------------------------------
% mainmatter
%
% This ensures we have our specific styles configured before the content
%----------------------------------------------------------------------------------------
\let\retep@oldmainmatter\mainmatter
\renewcommand{\mainmatter}{
	\retep@oldmainmatter% run old command
	\setchapterstyle{kao}% Default chaper heading style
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
	\setchapterstyle{kao} % Choose the default chapter heading style
	%----------------------------------------------------------------------------------------
	% Page number on chapter pages
	% https://github.com/fmarotta/kaobook/issues/131#issuecomment-825535103
	%----------------------------------------------------------------------------------------
	\renewcommand{\chapterpagestyle}{pagenum.scrheadings}%
	%\setchapterstyle{plain} % Output plain chapters from this point onwards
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
% Mark index entry as the primary definition by rendering it in bold green:
%
% \index{keyname|indexdefinition}
%----------------------------------------------------------------------------------------
\newcommand{\indexdefinition}[1]{\retep@indexdefformat{\hypersetup{linkcolor=\retep@indexdefcolor}#1}}

%----------------------------------------------------------------------------------------
% Page numbering
%----------------------------------------------------------------------------------------

% kaobook uses \@baseclass to refer to it's base class scrbook so these we pass to it
% Set page style of blank pages
%\PassOptionsToClass{cleardoublepage=scrheadings}{\retepbook@baseclass}
%\KOMAoptions{cleardoublepage=plain}
\KOMAoptions{cleardoublepage=scrheadings}
