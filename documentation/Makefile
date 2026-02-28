# The book name to generate
BOOK=retep
BOOK_DEPS=examples
BOOK_CLEAN=cleanexamples
include ../Makefile.inc
include ../Makefile.common
include ../Makefile.book

.PHONY:	examples cleanexamples

examples:
	@$(MAKE) -C examples all

cleanexamples:
	@$(MAKEQUIET) -C examples clean
