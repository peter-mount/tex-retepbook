include ../Makefile.inc
include ../Makefile.common

all: $(BUILD)/content.tex

clean:
	@$(call LOGPWD,"CLEAN")
	@$(call EXEC,$(RM) -rf $(BUILD))

$(BUILD)/content.tex:\
		retep.sty \
		retepbook.cls \
		retep-appendix.sty \
		retep-color.sty \
		retep-common.sty \
		retep-identifiers.sty \
		retep-index.sty \
		retep-keys.sty \
		retep-math.sty \
		retep-nomencl.sty \
		retep-paper.sty \
		retep-part.sty\
		retep-programming.sty
	@$(call LOG,"PARSEDOC","$@")
	@$(PARSEDOC) -o $@ -d $(DIST) $^

#	@$(call EXEC,$(PARSEDOC) -o $@ -d $(DIST) $^)
