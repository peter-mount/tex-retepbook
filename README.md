# retep

This is my package for LaTeX used in all of my books.

This provides a document class called retepBook which can produce books tailored to print on A5 paper.
It is similar to the popular kaobook class, except that this class includes a lot more features than is in that class.

The reason for using A5 and not A4 is in the documentation.

## Contents

* src source files for the package
* documentation the documentation
* go source files for our tool to generate the documentation
* Makefile gnu makefile to build the documentation and strip the sources

## Requirements

* tex-live 2026 or later
* go go1.24.0 or later for builds only

Go is only required to build the package and the documentation.

However, you can use the sources directly so building is not necessary.

## Local installation in tex-live

On my machine I have the sources linked into tex-live.
Presuming this repository is checkout in the directory `/home/peter/area51/retep/`
then the following points tex-live to it.

    sudo mkdir -p /usr/local/texlive/texmf-local/tex/latex
    cd /usr/local/texlive/texmf-local/tex/latex
    sudo ln -s /home/peter/area51/retep/src/ retep
    sudo mktexlsr

Your setup may vary

## Stability

This is now relatively stable to the point I'm publishing this.
It is, however, not yet complete - especially in the documentation front.

I'm publishing this now as a beta level project for health reasons.
I've not been well for the last year, to the point that I stopped all projects a year ago.
Last August I started to do some writing as a means to try to keep myself busy, so this repository and another one containing a book came into existence.

However, the last few weeks I've been getting worse, so I've got both to a point where I can make an initial version public.
Later, depending on how my health goes, I will try to finish both projects.

## Building

To build simply run make

    make

Alternatively to ensure everything has been cleaned up before running:

    make clean all

You will find that the following will be generated:

### Adding new packages

Whenever I add a new package to the repository, the first time it's been created I have to run mktextlsr tex-live to know about it.

    sudo mktexlsr

## Building

To build simply run make:

    make

This will generate:
* `dist`    directory containing the stripped version of the packages.
* `build`   directory containing .tex files containing the implementation documentation included in the main documentation.
* Under documentation:
  * `retep.pdf` documentation in PDF format using A5 paper
  * `retep-print.pdf` documentation in PDF format suitable for printing duplex on A4 paper. Each physical sheet contains 4 pages.

To remove all aux generated files, directories and aux files:

    make clean

### Other targets

* `make clean all` clean and then build in one step
