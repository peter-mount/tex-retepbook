#!/bin/bash
#
# Generates an associated -print.tex file to print an A5 book on A4 paper
#
# ./scripts/print.sh full
TEXFILE="$1"

cat << EOF
% GENERATED at $(date)
% =============================================================================
% Generates a copy of full.pdf which can be printed on a
% suitable duplex capable printer.
%
% The PDF generated here is in A4 with two A5 pages from
% the source full.pdf document per side.
%
% When Printing you need to ensure that you print this
% file with the following settings:
%
%	Paper Size:			A4
%	Two Sided / Duplex:	Long Edge
%	Orientation:		Landscape
% =============================================================================

% Note: Set landscape here and NOT in \includepdf as for some reason
% placing it there causes an errant "90" to appear in the output due to
% a required macro to be missing.
\documentclass[landscape,a4paper,final]{article}

\usepackage{pdfpages}

% With my copy of TeXlive 2025 (including updates as of for 2026-01-28)
% pdfpages fails as the \IfPDFManagementActiveF macro is missing, so this
% removes that issue
\providecommand{\IfPDFManagementActiveF}[1]{}

% An alternate method instead of using flip-other-edge in \includepdf below is
% to uncomment the following and remove flip-other-edge from \includepdf
%
%		\usepackage{everyshi}
%		\makeatletter
%		\EveryShipout{\ifodd\c@page\else\pdfpageattr{/Rotate 180}\fi}
%		\makeatother
%
% This will generate similar output but with an additional dependency.

\begin{document}
	\includepdf[pages=-,booklet,nup=2x1,flip-other-edge]{${TEXFILE}.pdf}
\end{document}
EOF

