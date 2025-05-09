# retep

This is my package for LaTeX used in all of my books.

## Contents
* retep.sty core package
* retepbook.cls documentclass
* reteprefs.sty reference extensions
* retepidentifiers.sty Common identifiers or programming languages or products
* reteplistings.sty listings customisations
* retepconsole.sty listings customisations for showing console output

## Kaobook

As we have a dependency on kaobook but it's not part of texlive, I've included it in here with the retep-prefix, so the following are also used internally:
* retep-kaobiblio.sty
* retep-kaobook.cls
* retep-kaohandt.cls
* retep-kaorefs.sty
* retep-kao.sty
* retep-kaotheorems.sty

These are used by this package but only the package names have been changed (in the file and the package names.
As such, this would make us incompatible if the kao packages/classes are also included in a document.

If necessary, I will revert this and remove them once I see kaobook more easily available.

## Development notes

I use tex-live and for me local packages are located on my Debian system under /usr/local/share/texmf/tex/latex

I have this package installed in that directory (either as an actual directory or a symlink to the work copy).

If any changes are made, specifically a new .cls, .sty etc is added - or removed, then I have to run the following before LaTeX provided by tex-live detects it:

    cd /usr/local/share/texmf/tex/latex
    sudo mktexlsr

