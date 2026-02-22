package state

import (
	"bufio"
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	task2 "github.com/peter-mount/retep/go/util/task"
	"os"
	"strings"
)

// ForEachCommandArg factory which will run util against each file with a State object present
func ForEachCommandArg(task task2.Task) task2.Task {
	return func(ctx context.Context) error {
		args := task2.GetCommandArgs(ctx)
		for _, fileName := range args {
			var fi os.FileInfo
			fi, err := os.Stat(fileName)
			if err != nil {
				return err
			}

			if fi.IsDir() {
				return fmt.Errorf("%q is a directory", fileName)
			}

			state := NewState(fileName)
			state.Args = make([]string, len(args))
			copy(state.Args, args)

			err = task.Do(state.WithKey(ctx))
			if err != nil {
				return err
			}
		}

		return nil
	}
}

func ExcludeFiles(pat ...string) task2.Factory {
	return func(a task2.Task) task2.Task {

		for _, p := range pat {
			pStar, sStar := strings.HasPrefix(p, "*"), strings.HasSuffix(p, "*")
			p = strings.Trim(p, " *")
			switch {
			case pStar && sStar:
				a = a.Using(excludePath(strings.Contains, p))
			case pStar:
				a = a.Using(excludePath(strings.HasSuffix, p))
			case sStar:
				a = a.Using(excludePath(strings.HasPrefix, p))
			default:
				a = a.Using(excludePath(util.Equals, p))
			}
		}

		return a
	}
}

func excludePath(m func(string, string) bool, p string) task2.Factory {
	return func(a task2.Task) task2.Task {
		return func(ctx context.Context) error {
			state := GetState(ctx)
			if m(state.FileName, p) {
				return nil
			}
			return a.Do(ctx)
		}
	}
}

// ForEachLineInFile generates a Task that will be passed each line in a file
func ForEachLineInFile(task task2.Task) task2.Task {
	return func(ctx context.Context) error {
		state := GetState(ctx)

		if util.IsVerbose() {
			fmt.Printf("ForEachLineInFile: Open %s\n", state.FileName)
		}
		f, err := os.Open(state.FileName)
		if err != nil {
			return err
		}
		defer func() {
			f.Close()
			if util.IsVerbose() {
				fmt.Printf("ForEachLineInFile: Close %s\n", state.FileName)
			}
		}()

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
