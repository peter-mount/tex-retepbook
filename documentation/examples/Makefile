include ../../Makefile.inc
include ../../Makefile.common

.PHONY: all clean

all: maincover.pdf

.PHONY: realall
realall: $(patsubst %.tex, %.pdf, $(wildcard *.tex))

%.pdf: %.tex
	@# These make it easier to parse the build log
	@echo
	@echo "Compiling example $<"
	@#
	@-$(PDFLATEX_DRAFT) $< >>make.log 2>&1 || true
	@$(PDFLATEX) $< >>make.log 2>&1 || true

clean:
	-$(RM) \
		*.pdf *.appendices\
		*.theorem *.remark *.example *.thm \
		*.part* \
		*-fig*.tex *.inputs \
		*.log *.aux *.spl \
		*.glo *.idx *.toc \
		*.ilg *.ind *.out *.lof \
		*.lol *.run.xml *.glg *.synctex* \
		*.lot *.bbl *.blg *.gls \
		*.dvi *.ps *.hd *.rpi *.notes \
		*.nls \
		*.xdy *.mw *.nlo *.bcf \
		*.tlt

# Used when developing cover pages
work: maincover.pdf coverpage1.pdf
	@-$(RM) \
		coverpage4.pdf \
		*.log *.aux *.spl \
		*.glo *.idx *.toc \
		*.ilg *.ind *.out *.lof \
		*.lol *.run.xml *.glg *.synctex* \
		*.lot *.bbl *.blg *.gls \
		*.dvi *.ps *.hd *.rpi *.notes \
		*.nls \
		*.xdy *.mw *.nlo *.bcf \
		*.tlt
	@make -s coverpage4.pdf
	@../../texdebug debug coverpage4.log
