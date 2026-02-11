include ../Makefile.inc

BOOK=retep

MAKE=make -s --no-print-directory

.PHONY: book print clean $(BOOK)-pre $(BOOK)-generate

all: book print

book:
	@$(call LOG,"GENERATE PDF","$(BOOK)")
	@$(MAKE) $(BOOK)-pre
	@$(MAKE) $(BOOK).nls $(BOOK).bbl $(BOOK).glo
	@$(MAKE) $(BOOK)-generate

# This target compiles a pdf based on the normal pdf file but to allow for it to be printed on A4 paper.
# As the main pdf file is formatted for A5 paper this then contains the book in boolket format, with 4 pages on each A4 sheet.
print: $(BOOK)-print.tex
	@$(call LOG,"GENERATE PDF","$@")
	@$(call LOG,"PDFLATEX","$(BOOK)-print")
	@- $(call EXEC,$(PDFLATEX) $(BOOK)-print || true)

$(BOOK)-print.tex:
	@$(call LOG,"GENERATE",$@)
	@$(PRINTPDF) $(BOOK) >$@

clean:
	@$(call LOG,"CLEAN")
	@$(call EXEC,$(RM) $(BOOK)-print.tex)
	@$(call EXEC,$(RM) \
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

# Creates the .pdf target and ensures that make makes a draft run then build
# any auxilary files and then finally compile the final pdf.
$(BOOK).pdf:

# This runs a draft before any index generation
$(BOOK)-pre:
	@$(call LOG,"PDFLATEX DRAFT","$(BOOK)")
	@- $(call EXEC,$(PDFLATEX_DRAFT) $(BOOK) || true)

# Run a final draft then the final build(s) once the indices have been built
#
# This is invoked via a sub make call and not as a dependency.
#
# Doing this allows for the $(BOOK)-pre dependency to be run for a second time
# after the aux files and before we run the final builds of the document.
$(BOOK)-generate: $(BOOK)-pre
	@- for attempt in $$(seq 1 $(TEX_ATTEMPTS)); do \
	     $(call LOG,"PDFLATEX $${attempt}/$(TEX_ATTEMPTS)","$(BOOK)"); \
	     $(call EXEC,$(PDFLATEX) $(BOOK) || true); \
	     if [[ $${attempt} -ge $(TEX_MINBUILDS) ]]; then \
		grep -q "^LaTeX Warning: Label(s) may have changed" "$(BOOK).log" || exit 0; \
	     fi; \
	   done; \
	   exit 0

# \subsection{Run Biber}
# This runs biber to build the bibliography for a root tex file
$(BOOK).bbl: $(BOOK).tex main.bib
	@$(call LOG,"BIBER","$(BOOK)")
	@- $(call EXEC,biber -output-directory . $(BOOK))

# \subsection{Nomenclature}
# Build the nomenclature for a root tex file
$(BOOK).nls: $(BOOK).tex
	@$(call LOG,"NOMENCLATURE","$(BOOK).nlo")
	@- $(call EXEC,makeindex $(BOOK).nlo -s nomencl.ist -o $@)

# Build the glossary for a root tex file
$(BOOK).glo: $(BOOK).tex
	@$(call LOG,"MAKEGLOSSARIES","$(BOOK)")
	@- $(call EXEC,makeglossaries -o $@ $(BOOK).tex)
