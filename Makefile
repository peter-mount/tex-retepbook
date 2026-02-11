
BUILD=build

LOG_FILE=make.log
LOG=(printf "%-14s %s\n" ${1} ${2})| tee -a $(LOG_FILE)

MAKE=make -s

# The All rule, this generates the PDF file
.PHONY: all clean

all:
	@$(RM) -f $(LOG_FILE)
	@$(MAKE) -C go
	@$(MAKE) -C src
	@$(MAKE) -C documentation book
	@$(MAKE) -C documentation print

clean:
	@$(MAKE) -C go clean
	@rm -f $(LOG_FILE)

# \subsection{Add the main book target}
# This generates the retep, retep.pdf and retep-print.pdf targets
$(eval $(call add_target, retep, documentation/retep.tex, $(PARSEDOC) build/content.tex))

$(PARSEDOC):
	@make -s -C go all
