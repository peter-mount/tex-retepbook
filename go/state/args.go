package state

import (
	"context"
	"fmt"
	task2 "github.com/peter-mount/retep/go/util/task"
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
