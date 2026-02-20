include ../Makefile.inc
include ../Makefile.common

all: test $(PARSEDOC) $(DEBUGGER)

clean:
	@$(call LOGPWD,"CLEAN")
	@$(call EXEC,$(RM) $(PARSEDOC) $(DEBUGGER))

#%% \section{Source documentation generation}
#%% Our custom tool to generate documentation from \teX source files
$(PARSEDOC): bin/parsedoc/main.go $(wildcard **/*.go)
	@$(call LOG,"GO BUILD", "$@")
	@go build -o $@ $<

$(DEBUGGER): bin/debugger/main.go $(wildcard **/*.go)
	@$(call LOG,"GO BUILD", "$@")
	@go build -o $@ $<

test:
	@$(call LOG,"GO TEST")
	@go test \
		github.com/peter-mount/retep/go/macros \
		github.com/peter-mount/retep/go/synopsis \
		github.com/peter-mount/retep/go/syntax \
		github.com/peter-mount/retep/go/util
