package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/peter-mount/retep/go/index"
	"github.com/peter-mount/retep/go/parser"
	"github.com/peter-mount/retep/go/util/task"
	"os"
)

func main() {
	indexFile := flag.String("o", "", "Target index tex file")
	distDir := flag.String("d", "", "Distribution directory")
	flag.Parse()

	if *indexFile == "" || *distDir == "" {
		flag.PrintDefaults()
		os.Exit(1)
	}

	err := task.Of().
		Then(parser.Parser).
		Using(index.NewIndex(*indexFile, *distDir)).
		Do(context.Background())

	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
