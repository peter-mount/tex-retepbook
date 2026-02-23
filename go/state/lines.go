package state

import (
	"context"
	task2 "github.com/peter-mount/retep/go/util/task"
)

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
