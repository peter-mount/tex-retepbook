package main

import (
	"flag"
	"fmt"
	"github.com/peter-mount/retep/parser"
	"os"
)

var (
	index *string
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
	// Create our index file
	indexFile, err := parser.NewIndex(*index)
	if err != nil {
		return err
	}
	defer indexFile.Close()

	return indexFile.ScanArgs()
}
