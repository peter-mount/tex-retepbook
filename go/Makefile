include ../Makefile.inc
include ../Makefile.common

all: test $(GENDOC)

clean:
	@$(call LOGPWD,"CLEAN")
	@$(call EXEC,$(RM) $(GENDOC))

#%% \section{Source documentation generation}
#%% Our custom tool to generate documentation from \teX source files
$(GENDOC): bin/main.go $(wildcard **/*.go)
	@$(call LOG,"GO BUILD", "$@")
	@go build -o $@ $<

test:
	@$(call LOG,"GO TEST")
	@go test \
		github.com/peter-mount/retep/go/auxfile \
		github.com/peter-mount/retep/go/logfile \
		github.com/peter-mount/retep/go/docs/macros \
		github.com/peter-mount/retep/go/docs/synopsis \
		github.com/peter-mount/retep/go/docs/syntax \
		github.com/peter-mount/retep/go/util
