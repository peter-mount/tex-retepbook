package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	index   *string
	destDir string

	indexFile *Writer
)

func main() {
	index = flag.String("o", "", "Target index tex file")
	flag.Parse()

	if *index == "" {
		flag.PrintDefaults()
		os.Exit(1)
	}

	err := startIndex()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func startIndex() error {
	// create destDir if it doesn't exist
	destDir = filepath.Dir(*index)
	err := os.MkdirAll(destDir, 0755)
	if err != nil {
		return err
	}

	// Create our index file
	indexFile, err = newWriter(*index)
	if err != nil {
		return err
	}
	defer indexFile.Close()
	indexFile.Comment("Created at %s", time.Now().Format(time.RFC1123))

	return scanArgs()
}

func scanArgs() (err error) {
	for _, arg := range flag.Args() {
		var fi os.FileInfo
		fi, err = os.Stat(arg)
		if err == nil {
			if fi.IsDir() {
				err = fmt.Errorf("%q is a directory", arg)
			} else {
				err = parseFile(arg)
			}
		}

		if err != nil {
			break
		}
	}
	return
}

func parseFile(fileName string) error {
	f, err := os.Open(fileName)
	if err != nil {
		return err
	}
	defer f.Close()

	baseFileName := filepath.Base(fileName)
	destName := filepath.Join(destDir, baseFileName)

	// Write to index file
	indexFile.Writef("\\input{%s}\n", destName)

	fmt.Printf("Creating: %s\n", destName)

	var w *Writer
	w, err = newWriter(destName)
	if err != nil {
		return err
	}
	defer w.Close()

	w.Comment("Created at %s", time.Now().Format(time.RFC1123))
	w.Comment("Source file: %s", baseFileName)

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		w.LineNo++
		if err = parseLine(w, scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}

type Writer struct {
	w         io.WriteCloser // Writer to file being generated
	LineNo    int            // Current line number in source
	InListing bool           // true if we are in listing mode
}

func newWriter(destName string) (*Writer, error) {
	w, err := os.Create(destName)
	if err != nil {
		return nil, err
	}
	return &Writer{w: w}, nil
}

func (w *Writer) Close() {
	w.endListing()
	_ = w.w.Close()
}

func (w *Writer) Writeln(s ...any) {
	w.endListing()
	_, _ = fmt.Fprintln(w.w, s...)
}

func (w *Writer) Writef(format string, args ...any) {
	w.endListing()
	_, _ = fmt.Fprintf(w.w, format, args...)
}

func (w *Writer) Comment(format string, args ...any) {
	w.endListing()
	w.Writef("%% "+format+"\n", args...)
}

func (w *Writer) startListing() {
	if !w.InListing {
		_, _ = fmt.Fprintf(w.w, "\\begin{reteplst}[firstnumber=%d]\n", w.LineNo)
		w.InListing = true
	}
}

func (w *Writer) endListing() {
	if w.InListing {
		_, _ = fmt.Fprintln(w.w, `\end{reteplst}`)
		w.InListing = false
	}
}

func (w *Writer) Listing(s string) {
	w.startListing()
	_, _ = fmt.Fprintf(w.w, "    %s\n", s)
}

func parseLine(w *Writer, line string) (err error) {
	trimmed := strings.TrimSpace(line)

	switch {
	// Blank line for the documentation text
	case trimmed == "%%",
		trimmed == "#%%":
		w.Writeln()

	// Lines starting with %% are documentation text
	case hasPrefix(trimmed, "%%"):
		w.Writeln(strings.TrimSpace(trimmed[2:]))

	// Lines starting #%% are also documentation, e.g. Makefile, shell scripts etc
	case hasPrefix(trimmed, "#%%"):
		w.Writeln(strings.TrimSpace(trimmed[3:]))

	// Default write the line as it is in the source file, so it gets put into a listing
	default:
		w.Listing(line)
	}

	return
}

// hasPrefix returns if a starts with b but is longer than b
func hasPrefix(a, b string) bool {
	return strings.HasPrefix(a, b) && len(a) > len(b)
}
