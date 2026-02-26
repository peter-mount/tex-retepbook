include ../Makefile.inc
include ../Makefile.common

all: test $(TEXDEBUG)

clean:
	@$(call LOGPWD,"GO CACHE","CLEAN")
	@#go cache clean
	@$(call LOGPWD,"CLEAN")
	@$(call EXEC,$(RM) $(TEXDEBUG))


#%% \section{Source documentation generation}
#%% Our custom tool to generate documentation from \teX source files
$(TEXDEBUG): bin/main.go $(wildcard **/*.go)
	@$(call LOG,"GO BUILD", "$@")
	@go build -o $@ $<

test:
	@$(call LOG,"GO TEST")
	@go test \
		github.com/peter-mount/retep/go/debug/auxfile \
		github.com/peter-mount/retep/go/debug/idxfile \
		github.com/peter-mount/retep/go/debug/logfile \
		github.com/peter-mount/retep/go/debug/nomencl \
		github.com/peter-mount/retep/go/debug/report \
		github.com/peter-mount/retep/go/gendoc/document \
		github.com/peter-mount/retep/go/gendoc/macros \
		github.com/peter-mount/retep/go/gendoc/synopsis \
		github.com/peter-mount/retep/go/gendoc/syntax \
		github.com/peter-mount/retep/go/util
