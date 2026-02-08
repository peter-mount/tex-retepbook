package parser

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (i *Index) ScanArgs() (err error) {
	for _, arg := range flag.Args() {
		var fi os.FileInfo
		fi, err = os.Stat(arg)
		if err == nil {
			if fi.IsDir() {
				err = fmt.Errorf("%q is a directory", arg)
			} else {
				err = i.ParseFile(arg)
			}
		}

		if err != nil {
			break
		}
	}
	return
}

func (i *Index) ParseFile(fileName string) error {
	f, err := os.Open(fileName)
	if err != nil {
		return err
	}
	defer f.Close()

	baseFileName := filepath.Base(fileName)
	packageName := strings.TrimSuffix(baseFileName, filepath.Ext(baseFileName))
	baseFileName = packageName + ".tex"
	destName := filepath.Join(i.destDir, baseFileName)

	i.AddFile(destName)

	fmt.Printf("Creating: %s\n", destName)

	var w *Writer
	w, err = NewWriter(fileName, destName)
	if err != nil {
		return err
	}
	defer w.Close()
	w.index = i

	w.Writef(`
%% Created at %s
%% Source file: %s
\chapter{%s}
\begin{widecontent}
`, time.Now().Format(time.RFC1123),
		baseFileName,
		packageName)
	defer func() {
		w.Writeln(`\end{widecontent}`)
	}()

	// \pkgIndex to include an index under the category of this packageName
	w.Writef("\\def\\pkgIndex#1{\\index{%s!#1}}\n", packageName)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		w.LineNo++
		if err = w.ParseLine(scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}
