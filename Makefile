
#MAKEFLAGS=-s

LOG_FILE=make.log
include Makefile.common

.PHONY: all clean build deploy

all: clean build deploy

clean:
	@$(MAKE) -C go clean
	@$(MAKE) -C src clean
	@$(MAKE) -C examples clean
	@$(MAKE) -C documentation clean
	-rm -f $(LOG_FILE)

build:
	$(RM) -f $(LOG_FILE)
	@$(MAKE) -C go
	@$(MAKE) -C src
	@$(MAKE) -C examples all
	@$(MAKE) -C documentation book
	@$(MAKE) -C documentation print

deploy:
#	@$(call LOG,"DEPLOY")
#	@$(call EXEC,cp -pv */*.pdf $(DIST))


debug:
	@$(MAKE) -C go clean all
	./texdebug debug documentation/*.log
