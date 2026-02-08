package main

import (
	"context"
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

	err := parser.Of().
		Then(parser.Parser).
		Using(parser.NewIndex(*index)).
		Do(context.Background())

	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
