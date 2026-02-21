package main

import (
	"fmt"
	"github.com/peter-mount/retep/go/cmd"
	_ "github.com/peter-mount/retep/go/debug"
	_ "github.com/peter-mount/retep/go/gendoc"
	"os"
)

func main() {
	if err := cmd.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
