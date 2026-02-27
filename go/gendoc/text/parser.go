package text

import "github.com/peter-mount/retep/go/util/task"

func Commands(a task.Task) task.Task {
	return a.
		Then(label).
		Then(environments).
		Then(notes)
}
