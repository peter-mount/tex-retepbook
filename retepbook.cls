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

% Set the default options
\PassOptionsToClass{a4paper}{\retepbook@baseclass}
\PassOptionsToClass{fontsize=10pt}{\retepbook@baseclass}
\PassOptionsToClass{twoside=true}{\retepbook@baseclass}
\PassOptionsToClass{numbers=noenddot}{\retepbook@baseclass}
\PassOptionsToClass{fontmethod=tex}{\retepbook@baseclass}
\PassOptionsToClass{titlepage=true}{\retepbook@baseclass}

% Pass through any other options to the base class
\DeclareOption*{\PassOptionsToClass{\CurrentOption}{\retepbook@baseclass}} 

\ProcessOptions\relax % Process the options

\LoadClass{\retepbook@baseclass} % Load the base class

\RequirePackage{retep} % Load the code common to all classes
%\usepackage{reteprefs}

%----------------------------------------------------------------------------------------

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
\makeindex[columns=3, title=Alphabetical Index, intoc, options=-s index]

\makeglossaries % Make LaTeX produce the files required to compile the glossary
%\input{glossary.tex} % Include the glossary definitions

\makenomenclature % Make LaTeX produce the files required to compile the nomenclature

% Reset sidenote counter at chapters
%\counterwithin*{sidenote}{chapter}

%----------------------------------------------------------------------------------------
% Document structure:
%
% \begin{document}
%	\input{frontmatter}		% The books own frontmatter
%	\maketitle				% Output all pages to this point
%	\input{preface}			% The books preface
%	\reteptoc					% The TOC, list of figures/tables etc
%	\mainmatter				% The start of the main book content
%	\setchapterstyle{kao}	% Choose the default chapter heading style
%	\input{content}			% Book content
%	\backmatter				% End of the books content
%	\input{content}
% \end{document}
%----------------------------------------------------------------------------------------

%----------------------------------------------------------------------------------------
% \reteptoc		The TOC, List of figures, tables etc in our specific format
%----------------------------------------------------------------------------------------
\newcommand{\reteptoc}{
	\begingroup % Local scope for the following commands
	
	% Define the style for the TOC, LOF, and LOT
	%\setstretch{1} % Uncomment to modify line spacing in the ToC
	%\hypersetup{linkcolor=blue} % Uncomment to set the colour of links in the ToC
	\setlength{\textheight}{230\hscale} % Manually adjust the height of the ToC pages
	
	% Turn on compatibility mode for the etoc package
	\etocstandarddisplaystyle % "toc display" as if etoc was not loaded
	\etocstandardlines % "toc lines as if etoc was not loaded
	
	\tableofcontents % Output the table of contents
	
	% see below but this forces pages to follow without blanks
	\let\cleardoublepage\clearpage
	
	%\addcontentsline{toc}{chapter}{\listfigurename}
	\listoffigures % Output the list of figures
	
	% Comment both of the following lines to have the LOF and the LOT on 
	% different pages
	%\let\cleardoublepage\bigskip
	%\let\clearpage\bigskip
	
	%\addcontentsline{toc}{chapter}{\listtablename}
	\listoftables % Output the list of tables
	
	%\addcontentsline{toc}{chapter}{\lstlistlistingname}
	\listoflstlistings % Output the list of listings
	
	\endgroup%
	
	% I prefer the nomenclature to be at the start of the books
	%
	% The nomenclature needs to be compiled on the command line with:
	%	makeindex main.nlo -s nomencl.ist -o main.nls
	% from the template directory
	%
	%\nomenclature{$c$}{Speed of light in a vacuum inertial frame}
	%\nomenclature{$h$}{Planck constant}
	\renewcommand{\nomname}{Notation} % Rename the default 'Nomenclature'
	\renewcommand{\nompreamble}{The next list describes the symbols that will be later used within the body of the book.} % Prepend this text to the nomenclature
	\renewcommand{\nomlabelwidth}{2cm} % This defaults to 1cm for the symbols but we need more room
}

%----------------------------------------------------------------------------------------
%----------------------------------------------------------------------------------------
\newcommand{\retepbackmatter}{
}
%----------------------------------------------------------------------------------------

%----------------------------------------------------------------------------------------
% \marginnotelst Margin note for inclusion within listings, this will show the line number
% it is referencing.
%
% The first parameter is optional but if present is placed at the start of the marginnote
% content before the line number.
%
% Hack:	If the \marginnotelst covers the listings title at the start then use [\enspace]
% 		or [\ ] as the first argument.
%		This is enough to push it down and format correctly.
%----------------------------------------------------------------------------------------
\newcommand{\marginnotelst}[2][]{\marginnote{#1\begin{flushleft}\textbf{Line \thelstnumber{}:} {#2}\end{flushleft}}}
