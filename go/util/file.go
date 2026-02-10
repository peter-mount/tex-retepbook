package util

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	state2 "github.com/peter-mount/retep/go/state"
	"os"
	"strings"
)

// ScanArgs factory which will run util against each file with a State
// object present
func ScanArgs(task Task) Task {
	return func(ctx context.Context) error {
		for _, fileName := range flag.Args() {
			var fi os.FileInfo
			fi, err := os.Stat(fileName)
			if err != nil {
				return err
			}

			if fi.IsDir() {
				return fmt.Errorf("%q is a directory", fileName)
			}

			state := state2.NewState(fileName)
			err = task.Do(state.WithKey(ctx))
			if err != nil {
				return err
			}
		}

		return nil
	}
}

// FileScanner generates a Task that will be passed each line in a file
func FileScanner(task Task) Task {
	return func(ctx context.Context) error {
		state := state2.GetState(ctx)

		f, err := os.Open(state.FileName)
		if err != nil {
			return err
		}
		defer f.Close()

		// reset the state
		state.LineNo = 0

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			state.LineNo++
			state.RawLine = scanner.Text()
			state.TrimmedLine = strings.TrimSpace(state.RawLine)

			err = task.Do(ctx)
			if err != nil {
				if err == AbortTask {
					return nil
				}
				return err
			}
		}
		return scanner.Err()
	}
}
