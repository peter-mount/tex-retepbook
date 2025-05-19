
.PHONY: all clean

all:
	@make -C documentation all

clean:
	@make -C documentation clean
	@$(RM)  *.pdf *.retep \
		*.log *.aux *.spl \
		*.cfg *.glo *.idx *.toc \
		*.ilg *.ind *.out *.lof \
		*.lol *.run.xml *.glg *.synctex* \
		*.lot *.bbl *.blg *.gls \
		*.dvi *.ps *.hd *.rpi *.notes \
		*.nls \
		*.xdy *.mw *.nlo *.bcf

