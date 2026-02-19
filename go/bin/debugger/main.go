package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/peter-mount/retep/go/debug"
	"github.com/peter-mount/retep/go/util/file"
	"github.com/peter-mount/retep/go/util/task"
	"os"
)

func main() {
	followFile := flag.Bool("F", false, "Follow log in real time")
	flag.Parse()

	projects := flag.Args()

	switch {
	case len(projects) == 0:
		flag.PrintDefaults()
		os.Exit(1)

	case *followFile && len(projects) > 1:
		_, _ = fmt.Fprintln(os.Stderr, "Can only follow one project at a time")
		os.Exit(1)

	case *followFile:

	default:
		if err := task.Of().
			Then(debug.AddLogLine).
			Then(debug.DebugPackages).
			Then(debug.DebugError).
			//EndMatch().
			//
			Using(file.Scanner).
			Using(debug.NewLogFile).
			Using(file.ScanArgs).
			//
			Do(context.Background()); err != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

}
