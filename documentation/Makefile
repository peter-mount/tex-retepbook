
BUILD=build
PARSEDOC=./parsedoc

.PHONY: all clean

all: retep.pdf

retep.pdf: retep.tex $(PARSEDOC)
	$(PARSEDOC) -o $(BUILD) ../retep-identifiers.sty

$(PARSEDOC): parsedoc.go
	go build -o $@ $<

clean:
	-rm -rf $(BUILD) $(PARSEDOC)
	-rm -f *.pdf \
		*.retep *.appendices \
		*.log *.aux *.spl \
		*.glo *.idx *.toc \
		*.ilg *.ind *.out *.lof \
		*.lol *.run.xml *.glg *.synctex* \
		*.lot *.bbl *.blg *.gls \
		*.dvi *.ps *.hd *.rpi *.notes \
		*.nls \
		*.xdy *.mw *.nlo *.bcf