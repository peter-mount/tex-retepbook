include ../Makefile.inc
include ../Makefile.common

all: $(BUILD)/content.tex

clean:
	-$(RM) -rf $(BUILD)

$(BUILD)/content.tex:\
		retep.sty \
		retepbook.cls \
		retep-appendix.sty \
		retep-color.sty \
		retep-common.sty \
		retep-covers.sty \
		retep-identifiers.sty \
		retep-index.sty \
		retep-keys.sty \
		retep-math.sty \
		retep-nomencl.sty \
		retep-paper.sty \
		retep-part.sty\
		retep-programming.sty
	$(TEXDEBUG) gendoc -o $(BUILD) $^

# Version with -d to generate distribution files
#	$(TEXDEBUG) TEXDEBUG -o $(BUILD) -d $(DIST) $^

#	@$(call EXEC,$(PARSEDOC) -o $@ -d $(DIST) $^)
