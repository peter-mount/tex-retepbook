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
	flag.Parse()

	if err := task.Of().
		// Tasks on every line
		Then(debug.Counters).
		Then(debug.OutputFiles).
		Then(debug.Packages).
		Then(debug.FatalError).
		Then(debug.Errors).
		Then(debug.Warnings).
		//
		Using(debug.LogContext).
		Using(debug.AddLogLine).
		Using(file.Scanner).
		Using(debug.NewLogFile).
		Using(file.ScanArgs).
		//
		Do(context.Background()); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

}
