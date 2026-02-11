include ../Makefile.inc
include ../Makefile.common

all: $(PARSEDOC)

clean:
	@$(call LOGPWD,"CLEAN")
	@$(call EXEC,$(RM) $(PARSEDOC))

#%% \section{Source documentation generation}
#%% Our custom tool to generate documentation from \teX source files
$(PARSEDOC): bin/main.go $(wildcard **/*.go)
	@$(call LOG,"GO BUILD", "$@")
	@go build -o $@ $<
