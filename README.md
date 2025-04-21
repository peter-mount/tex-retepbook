# retep

This is my package for LaTeX used in all of my books.

## Contents
* retep.sty core package
* retepbook.cls documentclass
* reteprefs.sty reference extensions
* retepidentifiers.sty Common identifiers or programming languages or products
* reteplistings.sty listings customisations
* retepconsole.sty listings customisations for showing console output

## development notes

I use tex-live and for me local packages are located on my Debian system under /usr/local/share/texmf/tex/latex

I have this package and it's dependency kao installed in that directory (either as an actual directory or a symlink to the work copy).

If any changes are made, specifically a new .cls, .sty etc is added - or removed, then I have to run the following before LaTeX provided by tex-live detects it:

    cd /usr/local/share/texmf/tex/latex
    sudo mktexlsr
