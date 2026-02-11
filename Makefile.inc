# Target directory to receive the generated documentation
BUILD=../build
# Target directory to receive the compiled (stripped) .tex files of the package
DIST=../dist
# Source file for the package
SRC=../src

# Our own tool to build the documentation
PARSEDOC=../parsedoc

# Script to generate -print.tex
PRINTPDF=../print.sh

# Path to the index.ist file defining our index format.
# This is an environment variable which makeindex uses as the search path for styles
export INDEXSTYLE=..

# Log file for everything in make
LOG_FILE = ../make.log
