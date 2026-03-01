include ../../Makefile.inc
include ../../Makefile.common

.PHONY: all clean

all: $(patsubst %.tex, %.pdf, $(wildcard *.tex))

%.pdf: %.tex
	@# These make it easier to parse the build log
	@echo
	@echo "Compiling example $<"
	@echo
	@#
	-$(PDFLATEX_DRAFT) $< || true
	$(PDFLATEX) $< || true

clean:
	-$(RM) \
		*.pdf \
		*.log *.aux *.spl \
		*.glo *.idx *.toc \
		*.ilg *.ind *.out *.lof \
		*.lol *.run.xml *.glg *.synctex* \
		*.lot *.bbl *.blg *.gls \
		*.dvi *.ps *.hd *.rpi *.notes \
		*.nls \
		*.xdy *.mw *.nlo *.bcf \
		*.tlt
