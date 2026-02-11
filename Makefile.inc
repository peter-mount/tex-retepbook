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

# Max number of attempts to build a non-draft tex file
TEX_ATTEMPTS=5

# Minimum number of builds to run before testing to see if more builds
# are required. TEX_MINBUILDS must be <= TEX_ATTEMPTS
TEX_MINBUILDS=3

# Shell to run
SHELL=/bin/bash

# Log file for everything in make
LOG_FILE = ../make.log

# Log to the console.
# $(call LOG,key,value)
LOG=(printf "%-14s %s\n" ${1} ${2})| tee -a $(LOG_FILE)

# Execute a command and send all output to the log file
# $(call EXEC,command args)
EXEC=(${1}) >>$(LOG_FILE) 2>&1

# Make a directory if it does not exist
# $(call MKDIR,directory)
MKDIR=if [ ! -d "${1}" ];then $(call LOG,"MKDIR",${1});mkdir -p "${1}";fi

# Command name and arguments to invoke pdflatex both in final and draft modes
PDFLATEX=pdflatex -interaction=batchmode -shell-escape
PDFLATEX_DRAFT=$(PDFLATEX) -draftmode
