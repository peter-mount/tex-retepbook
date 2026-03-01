include ../Makefile.inc
include ../Makefile.common

all: test $(TEXDEBUG)

clean:
	-$(RM) $(TEXDEBUG)

$(TEXDEBUG): bin/main.go $(wildcard **/*.go)
	go build -o $@ $<

test:
	go test \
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
