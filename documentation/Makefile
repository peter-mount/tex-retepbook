#%% \chapter{Makefile}
#%% This is a simple example of a Makefile to compile a single book.
#%%
#%% In this specific instance this builds the book you are reading.
#%%
#%% Target directory to receive the generated documentation
BUILD=build
DIST=dist

#%% Our own tool to build the documentation
PARSEDOC=./parsedoc

#%% Max number of attempts to build a non-draft tex file
TEX_ATTEMPTS=5

#%% Minimum number of builds to run before testing to see if more builds
#%% are required. TEX_MINBUILDS must be <= TEX_ATTEMPTS
TEX_MINBUILDS=3

#%% Shell to run
SHELL=/bin/bash

#%% Log file for everything in make
LOG_FILE = make.log

#%% Log to the console.
# $(call LOG,key,value)
LOG=(printf "%-14s %s\n" ${1} ${2})| tee -a $(LOG_FILE)

#%% Execute a command and send all output to the log file
# $(call EXEC,command args)
EXEC=(${1}) >>$(LOG_FILE) 2>&1

#%% Make a directory if it does not exist
# $(call MKDIR,directory)
MKDIR=if [ ! -d "${1}" ];then $(call LOG,"MKDIR",${1});mkdir -p "${1}";fi

#%% Command name and arguments to invoke pdflatex both in final and draft modes
PDFLATEX=pdflatex -interaction=batchmode -shell-escape
PDFLATEX_DRAFT=$(PDFLATEX) -draftmode

#%% \section{All Rule}
#%% The All rule, this generates the PDF file
.PHONY: all clean

all:

#%% \section{add_target macro}
#%% This adds the target for a pdf file to all.
#%% This generates all of of the targets necessary to compile a single document.
#%%
#%% This will be run later to generate all of the rules necessary.
#%%
#%% \eg $(eval $(call add_target, retep, build/content.tex))
#%%
#%% Here the target to generate is \textbf{retep} so it will compile \textbf{retep.tex}
#%% into \textbf{retep.pdf}.
#%%
#%% The \textbf{build/content.tex} is an optional dependency, in this case our generated
#%% documentation.
define add_target
all: ${1}

#%% Define phony targets
.PHONY: ${1} ${1}-pre ${1}-generate

#%% If we called add_target with "full" then this create the target with that name
#%% which then cleans the make.log file, ensures our tool is built then full.pdf
#%% and full-print.pdf
${1}: cleanlog $(PARSEDOC) ${1}.pdf ${1}-print.pdf

#%% \subsection{.pdf target}
#%% Creates the .pdf target and ensures that make makes a draft run then build
#%% any auxilary files and then finally compile the final pdf.
${1}.pdf: ${1}.tex ${2} ${1}-pre ${1}.nls ${1}.idx ${1}.bbl ${1}.glo
	@make -s ${1}-generate

#%% This runs a draft before any index generation
${1}-pre:
	@$(call LOG,"PDFLATEX DRAFT","${1}")
	@- $$(call EXEC,$(PDFLATEX_DRAFT) ${1} || true)

#%% Run a final draft then the final build(s) once the indices have been built
#%%
#%% This is invoked via a sub make call and not as a dependency.
#%%
#%% Doing this allows for the ${1}-pre dependency to be run for a second time
#%% after the aux files and before we run the final builds of the document.
${1}-generate: ${1}-pre
	@- for attempt in $$$$(seq 1 $(TEX_ATTEMPTS)); do \
	     $$(call LOG,"PDFLATEX $$$${attempt}/$(TEX_ATTEMPTS)","${1}"); \
	     $$(call EXEC,$(PDFLATEX) ${1} || true); \
	     if [[ $$$${attempt} -ge $(TEX_MINBUILDS) ]]; then \
		grep -q "^LaTeX Warning: Label(s) may have changed" "${1}.log" || exit 0; \
	     fi; \
	   done; \
	   exit 0

#%% \subsection{-print.pdf target}
#%% This target compiles a pdf based on the normal pdf file
#%% but to allow for it to be printed on A4 paper.
#%%
#%% As the main pdf file is formatted for A5 paper this
#%% then contains the book in boolket format, with 4 pages
#%% on each A4 sheet.
${1}-print.pdf: ${1}.pdf ${1}-print.tex
	@$(call LOG,"PDFLATEX","${1}-print")
	@- $$(call EXEC,$(PDFLATEX) ${1}-print || true)

.PHONY: ${1}-print.tex
${1}-print.tex:
	@$(call LOG,"GENERATE",$$@)
	@./print.sh ${1} >$$@
endef

#%% \subsection{Add the main book target}
#%% This generates the retep, retep.pdf and retep-print.pdf targets
$(eval $(call add_target, retep, $(PARSEDOC) build/content.tex))

#%% \section{Auxilary file rules}
#%% Build rules for the various aux files, indices etc

#%% \subsection{Run Biber}
#%% This runs biber to build the bibliography for a root tex file
%.bbl: %.tex main.bib
	@$(call LOG,"BIBER","$*")
	@- $(call EXEC,biber -output-directory . $*)

#%% \subsection{Nomenclature}
#%% Build the nomenclature for a root tex file
%.nls: %.tex
	@$(call LOG,"NOMENCLATURE","$*.nlo")
	@- $(call EXEC,makeindex $*.nlo -s nomencl.ist -o $@)

# Build the index - usually \LaTeX does this internally so this doesn't get run
%.idx: %.tex
	@$(call LOG,"MAKEINDEX","$*.idx")
	@- $(call EXEC,makeindex $*.idx -s index.ist -o $@)

# Build the glossary for a root tex file
%.glo: %.tex
	@$(call LOG,"MAKEGLOSSARIES","$*")
	@- $(call EXEC,makeglossaries $*)

#%% \section{Source documentation generation}
#%% Our custom tool to generate documentation from \teX source files
$(PARSEDOC): parsedoc.go
	@$(call LOG,"GO BUILD", "$@")
	@go build -o $@ $<

#%% Rule to generate \textbf{content.tex} which itself contains a link to every file thats been documented
#$(BUILD)/content.tex: ../retepbook.cls ../retep.sty $(wildcard ../retep-*.sty)
$(BUILD)/content.tex: ../retep-color.sty ../retep-index.sty ../retep-identifiers.sty
	@$(call LOG,"PARSEDOC","$@")
	@$(PARSEDOC) -o $@ -d $(DIST) $^

#%% \section{clean target}
#%% Here we remove all temporary files as well as any generated PDF
clean: cleanlog
	@$(call LOG,"CLEAN")
	@$(call EXEC,$(RM) -rf $(BUILD) $(DIST))
	@$(call EXEC,$(RM) \
 		$(PARSEDOC) \
		*.pdf \
		*.retep *.appendices \
		*.log *.aux *.spl \
		*.glo *.idx *.toc \
		*.ilg *.ind *.out *.lof \
		*.lol *.run.xml *.glg *.synctex* \
		*.lot *.bbl *.blg *.gls \
		*.dvi *.ps *.hd *.rpi *.notes \
		*.nls \
		*.xdy *.mw *.nlo *.bcf )

# cleanlog clears the log file. Always place this first in other clean's and in start targets
cleanlog:
	@$(call EXEC,$(RM) $(LOG_FILE))
