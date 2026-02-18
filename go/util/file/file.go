package file

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	state2 "github.com/peter-mount/retep/go/state"
	task2 "github.com/peter-mount/retep/go/util/task"
	"os"
)

// ScanArgs factory which will run util against each file with a State
// object present
func ScanArgs(task task2.Task) task2.Task {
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

// Scanner generates a Task that will be passed each line in a file
func Scanner(task task2.Task) task2.Task {
	return func(ctx context.Context) error {
		state := state2.GetState(ctx)

		f, err := os.Open(state.FileName)
		if err != nil {
			return err
		}
		defer f.Close()

		// reset the state
		fileLineCount := 0

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			fileLineCount++

			// This ensures state has this number initially
			state.LineNo = fileLineCount
			state.SetLine(scanner.Text())
			task2.SetMatchContext(state.TrimmedLine, ctx)

			err = task.Do(ctx)
			if err != nil {
				if task2.IsAbort(err) {
					return nil
				}
				return err
			}
		}
		return scanner.Err()
	}
}
