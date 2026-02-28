include ../../Makefile.inc
include ../../Makefile.common

.PHONY: all clean

all: coverpage1.pdf coverpage2.pdf

%.pdf: %.tex
	@$(call LOG,"PDFLATEX DRAFT","$<")
	@- $(call EXEC,$(PDFLATEX_DRAFT) $< || true)
	@$(call LOG,"PDFLATEX","$<")
	@$(call EXEC,$(PDFLATEX) $< || true)

clean:
	@$(call LOGPWD,"CLEAN")
	@$(call EXEC,$(RM) \
		*.pdf \
		*.log *.aux *.spl \
		*.glo *.idx *.toc \
		*.ilg *.ind *.out *.lof \
		*.lol *.run.xml *.glg *.synctex* \
		*.lot *.bbl *.blg *.gls \
		*.dvi *.ps *.hd *.rpi *.notes \
		*.nls \
		*.xdy *.mw *.nlo *.bcf \
		*.tlt)
