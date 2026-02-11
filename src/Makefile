include ../Makefile.inc

all: $(BUILD)/content.tex

clean:
	@$(call LOG,"CLEAN")
	@$(call EXEC,$(RM) $(BUILD))

$(BUILD)/content.tex:\
		retepbook.cls \
		retep-color.sty \
		retep-keys.sty \
		retep-index.sty \
		retep-identifiers.sty \
		retep-paper.sty
	@$(call LOG,"PARSEDOC","$@")
	@$(call EXEC,$(PARSEDOC) -o $@ -d $(DIST) $^)
