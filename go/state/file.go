package state

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/util"
	task2 "github.com/peter-mount/retep/go/util/task"
	"strings"
)

// ForEachCommandArg factory which will run util against each file with a State object present
func ForEachCommandArg(task task2.Task) task2.Task {
	return func(ctx context.Context) error {
		global := GetGlobalState(ctx)
		return global.ForEachArg(func(fileName string) error {
			file := global.GetFile(fileName)

			if file.IsDir() {
				return fmt.Errorf("%q is a directory", fileName)
			}

			state := NewState(fileName)

			return task.Do(state.WithKey(ctx))
		})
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
		return GetGlobalState(ctx).
			OpenFileLines(state.FileName,
				func(lineNo int, line string) error {
					// reset the state
					state.LineNo = lineNo
					state.SetLine(line)
					task2.SetMatchContext(state.TrimmedLine, ctx)

					err := task.Do(ctx)
					if task2.IsAbort(err) {
						return nil
					}
					return err
				})
	}
}
