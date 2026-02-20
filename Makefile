
LOG_FILE=make.log
include Makefile.common

.PHONY: all clean build deploy

all: clean build deploy

clean:
	@$(MAKEQUIET) -C go clean
	@$(MAKEQUIET) -C src clean
	@$(MAKEQUIET) -C documentation clean
	@rm -f $(LOG_FILE)

build:
	@$(RM) -f $(LOG_FILE)
	@$(MAKE) -C go
	@$(MAKE) -C src
	@$(MAKE) -C documentation book
	@$(MAKE) -C documentation print

deploy:
#	@$(call LOG,"DEPLOY")
#	@$(call EXEC,cp -pv */*.pdf $(DIST))


debug:
	@$(MAKE) -C go clean all
	./debugger -o report.html documentation/retep.log
