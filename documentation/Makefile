# This file is documented within Volume 0
# as part of the documentation on how
# the builds work.
#
#Please refer to that volume on how this
# Makefile works
#
# Do not use $(PWD) here as that causes makeindex etc to fail
# as they cannot tell if the directory is a child of the current
# one so fail safe with it's security policies.
#
BUILD=build
DIST=dist

# pdflatex command lines for normal and draft modes
PDFLATEX=pdflatex -interaction=batchmode -output-directory $(BUILD)
PDFLATEX_DRAFT=$(PDFLATEX) -draftmode

# The directory name for the distribution files
DISTRO=retep
DISTRO_DIR=$(BUILD)/$(DISTRO)

# Used to generate tar & zip files
TAR	= mkdir -p $(DIST);\
	  cd $(BUILD);\
	  tar -cvzpf $(subst .pdf,.tgz,$1) $(subst $(BUILD)/,,$2)

ZIP	= mkdir -p $(DIST);\
	  cd $(BUILD);\
	  zip -r $(subst .pdf,.zip,$1) $(subst $(BUILD)/,,$2)

.PHONY: all clean init

# ================================================================================
# This section is only used locally

# all rule to build all volumes, only used locally
all: retep

# Targets for each volume
.PHONY: retep

retep: $(BUILD)/retep.pdf

# ================================================================================
# Build rules - these should output to $(BUILD)

# Rule to build pdf files from a root tex file
$(BUILD)/%.pdf: %.tex
	mkdir -pv $(BUILD)
	./scripts/genmetadata.sh
	./scripts/applyhacks.sh $(BUILD) $*
	- $(PDFLATEX_DRAFT) $<
	make -s $(BUILD)/$*.nls
	make -s $(BUILD)/$*.idx
	make -s $(BUILD)/$*.bbl
	make -s $(BUILD)/$*.glo
	- $(PDFLATEX_DRAFT) $<
	- ./scripts/repeat.sh $(BUILD) $* $(PDFLATEX) $<

# Run biber to build the bibliography for a root tex file
.PHONY: $(BUILD)/%.bbl
$(BUILD)/%.bbl:
	- biber -output-directory $(BUILD) $*

# Build the nomenclature for a root tex file
.PHONY: $(BUILD)/%.nls
$(BUILD)/%.nls:
	- makeindex $(BUILD)/$*.nlo -s nomencl.ist -o $@

# Build the index - usually \LaTeX does this internally so this doesn't get run
.PHONY: $(BUILD)/%.idx
$(BUILD)/%.idx:
	- makeindex $(BUILD)/$*.idx -s index.ist -o $@

# Build the glossary for a root tex file
.PHONY: $(BUILD)/%.glo
$(BUILD)/%.glo:
	- makeglossaries $*

# ================================================================================
# rule to remove all aux files
#
# .rf is one of our own aux file types, but we also remove any generated tex files
# as well as the build and dist directories.
#
# The others in the root directory is just to clean up third party tools not
# knowing we build in a subdirectory. These include TeXstudio
clean:
	$(RM)	metadata.tex
	$(RM) -rf $(BUILD) $(DIST)

# ================================================================================
# Distribution - used only by Jenkinsfile, not for normal use
# ================================================================================
# Rule to build a final PDF under $(DIST)
$(DIST)/$(DISTRO)-%.pdf: $(DISTRO_DIR)/$(DISTRO)-%.pdf
	mkdir -pv $(DIST)
	cp -pv $< $@

$(DISTRO_DIR)/$(DISTRO)-%.pdf: $(BUILD)/%.pdf
	mkdir -pv $(DISTRO_DIR)
	echo "Generating $(subst $(DIST)/, , $@)"
	cp -p $< $@

