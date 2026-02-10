package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/peter-mount/retep/go/parser"
	"os"
)

func main() {
	index := flag.String("o", "", "Target index tex file")
	distDir := flag.String("d", "", "Distribution directory")
	flag.Parse()

	if *index == "" || *distDir == "" {
		flag.PrintDefaults()
		os.Exit(1)
	}

	err := parser.Of().
		Then(parser.Parser).
		Using(parser.NewIndex(*index, *distDir)).
		Do(context.Background())

	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
