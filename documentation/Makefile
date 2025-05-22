# This file is documented within Volume 0
# as part of the documentation on how
# the builds work.
#
#Please refer to that volume on how this
# Makefile works
#
#BUILD=$(PWD)/build
#DIST=$(PWD)/dist
BUILD=build
DIST=dist

PDFLATEX=pdflatex -interaction=batchmode -output-directory $(BUILD)
PDFLATEX_DRAFT=$(PDFLATEX) -draftmode

# The directory name for the distribution files
DISTRO=retep
DISTRO_DIR=$(BUILD)/$(DISTRO)

# Used to generate tar & zip files
TAR	= @mkdir -p $(DIST);\
	  echo "TAR $(subst .pdf,.tgz,$(subst $(DIST)/, , $1))";\
	  cd $(BUILD);tar -cvzpf $(subst .pdf,.tgz,$1) $(subst $(BUILD)/,,$2)

ZIP	= @mkdir -p $(DIST);\
	  echo "ZIP $(subst .pdf,.zip,$(subst $(DIST)/, , $1))";\
	  cd $(BUILD);zip -r $(subst .pdf,.zip,$1) $(subst $(BUILD)/,,$2)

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
	@mkdir -pv $(BUILD)
	@./scripts/genmetadata.sh
	@./scripts/applyhacks.sh $(BUILD) $*
	@- $(PDFLATEX_DRAFT) $<
	@make -s $(BUILD)/$*.nls
	@make -s $(BUILD)/$*.idx
	@make -s $(BUILD)/$*.bbl
	@make -s $(BUILD)/$*.glo
	@- $(PDFLATEX_DRAFT) $<
	@- ./scripts/repeat.sh $(BUILD) $* $(PDFLATEX) $<

# Run biber to build the bibliography for a root tex file
.PHONY: $(BUILD)/%.bbl
$(BUILD)/%.bbl:
	@- biber -output-directory $(BUILD) $*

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
	@#(**\marginnotelst{Remove our generated tex files}*)
	@$(RM)	metadata.tex \
		vol0/figure-index.tex \
		vol0/picture-index.tex
	@#(**\marginnotelst{Generated files by make build}*)
	@$(RM) -rf $(BUILD) $(DIST)
	@#(**\marginnotelst{Remove generated pdf and standard aux files when built via TeXstudio etc}*)
	@$(RM)  *.pdf *.retep \
		*.log *.aux *.spl \
		*.cfg *.glo *.idx *.toc \
		*.ilg *.ind *.out *.lof \
		*.lol *.run.xml *.glg *.synctex* \
		*.lot *.bbl *.blg *.gls \
		*.dvi *.ps *.hd *.rpi *.notes \
		*.nls \
		*.xdy *.mw *.nlo *.bcf

# ================================================================================
# Distribution - used only by Jenkinsfile, not for normal use
# ================================================================================
# Rule to build a final PDF under $(DIST)
$(DIST)/$(DISTRO)-%.pdf: $(DISTRO_DIR)/$(DISTRO)-%.pdf
	@mkdir -pv $(DIST)
	@cp -pv $< $@

$(DISTRO_DIR)/$(DISTRO)-%.pdf: $(BUILD)/%.pdf
	@mkdir -pv $(DISTRO_DIR)
	@echo "Generating $(subst $(DIST)/, , $@)"
	@cp -p $< $@

