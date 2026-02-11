#%% \chapter{Makefile}
#%% This is a simple example of a Makefile to compile a single book.
#%%
#%% In this specific instance this builds the book you are reading.
#%%
#%% Target directory to receive the generated documentation
BUILD=build
#%% Target directory to receive the compiled (stripped) .tex files of the package
DIST=dist
#%% Source file for the package
SRC=src

#%% Our own tool to build the documentation
PARSEDOC=./parsedoc

#%% Script to generate -print.tex
PRINTPDF=./print.sh

#%% Max number of attempts to build a non-draft tex file
TEX_ATTEMPTS=5

#%% Minimum number of builds to run before testing to see if more builds
#%% are required. TEX_MINBUILDS must be <= TEX_ATTEMPTS
TEX_MINBUILDS=3

#%% Shell to run
SHELL=/bin/bash

#%% Log file for everything in make
LOG_FILE = make.log

#%% \section{All Rule}
#%% The All rule, this generates the PDF file
.PHONY: all clean

all:

#%% Include the common targets
include Makefile.inc

#%% \subsection{Add the main book target}
#%% This generates the retep, retep.pdf and retep-print.pdf targets
$(eval $(call add_target, retep, documentation/retep.tex, $(PARSEDOC) build/content.tex))

#%% \section{Source documentation generation}
#%% Our custom tool to generate documentation from \teX source files
$(PARSEDOC): go/bin/main.go $(wildcard go/*/*.go)
	@$(call LOG,"GO BUILD", "$@")
	@go build -o $@ $<

#%% Rule to generate \textbf{content.tex} which itself contains a link to every file thats been documented
#$(BUILD)/content.tex: ../retepbook.cls ../retep.sty $(wildcard ../retep-*.sty)
$(BUILD)/content.tex: \
		$(SRC)/retepbook.cls \
		$(SRC)/retep-color.sty \
		$(SRC)/retep-keys.sty \
		$(SRC)/retep-index.sty \
		$(SRC)/retep-identifiers.sty \
		$(SRC)/retep-paper.sty
	@$(call LOG,"PARSEDOC","$@")
	@$(call EXEC,$(PARSEDOC) -o $@ -d $(DIST) $^)

realclean:
	@$(call LOG,"REALCLEAN")
	@$(call EXEC,$(RM) $(PARSEDOC))
	@make -s clean