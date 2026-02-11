# retep

This is my package for LaTeX used in all of my books.

## Contents

* src source files for the package
* documentation the documentation
* go source files for our tool to generate the documentation
* Makefile gnu makefile to build the documentation and strip the sources

## Requirements

* tex-live 2025 or later
* go go1.24.0 or later for builds only

Go is only required to build the package and the documentation.

However, you can use the sources directly so building is not necessary.

## Building

To build simply run make

    make

Alternatively to ensure everything has been cleaned up before running:

    make clean all

You will find that the following will be generated:
    
## Local installation in tex-live

On my machine I have the sources linked into tex-live.
Presuming this repository is checkout in the directory `/home/peter/area51/retep/`
then the following points tex-live to it.

    sudo mkdir -p /usr/local/share/texmf/tex/latex
    cd /usr/local/share/texmf/tex/latex
    sudo ln -s /home/peter/area51/retep/src/ retep
    mktexlsr

### Adding new packages

Whenever I add a new package to the repository, the first time it's been created I have to run the following for tex-live to know about it.

    cd /usr/local/share/texmf/tex/latex
    mktexlsr

## Building

To build simply run make:

    make

This will generate:
* `dist`    directory containing the stripped version of the packages.
* `build`   directory containing .tex files containing the implementation documentation included in the main documentation.
* `retep.pdf` documentation in PDF format using A5 paper
* `retep-print.pdf` documentation in PDF format suitable for printing duplex on A4 paper. Each physical sheet contains 4 pages.

The aux files also exist in the repositories root directory.

To remove these files, directories and aux files:

    make clean

### Other targets

* `make clean all` clean and then build in one step
* `make realclean` remove the compiled go tool as well as running `clean`
* `make realclean all` if the build tool needs rebuilding, or it's not detecting a source change under the go directory
