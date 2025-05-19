#!/bin/bash
#
# Apply any hacks we need to make
#
# ./scripts/applyhacks.sh $(BUILD) $*

BUILD="$1"
JOBNAME="$2"

# Issue #1
# For some reason index is built in build but pdflatex cannot find it unless it's in the current directory
# so for now hack it with a symlink
echo "Hack: make index available to \printindex"
rm -f "${JOBNAME}.idx"
ln -s "${BUILD}/${JOBNAME}.idx"

