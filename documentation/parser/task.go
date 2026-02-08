package parser

import (
	"context"
	"fmt"
)

type TaskDef struct {
	// PreScan invoked on first scan, looking for definitions
	PreScan Task
	// GenDist invoked on second scan, generating the documentation
	GenDist Task
}

type Task func(context.Context) error

func Of(a ...Task) Task {
	switch len(a) {
	case 0:
		return nil
	case 1:
		return a[0]
	default:
		var r Task
		for _, t := range a {
			r = r.Then(t)
		}
		return r
	}
}

func (a Task) Then(b Task) Task {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	default:
		return func(ctx context.Context) error {
			err := a(ctx)
			if err == nil {
				err = b(ctx)
			}
			return err
		}
	}
}

// RunFirst is the reverse of Then, b is run first then a
func (a Task) RunFirst(b Task) Task {
	return b.Then(a)
}

func (a Task) Do(ctx context.Context) error {
	if a != nil {
		return a(ctx)
	}
	return nil
}

type TaskContext func(context.Context) context.Context

func (a Task) With(f TaskContext) Task {
	if f != nil {
		return func(ctx context.Context) error {
			return a.Do(f(ctx))
		}
	}
	return a
}

type TaskFactory func(Task) Task

func (a Task) Using(f TaskFactory) Task {
	if f == nil {
		return a
	}
	return f(a)
}

func (a Task) Match(task Task, f func(string, string) bool, searches ...string) Task {
	return func(ctx context.Context) error {
		for _, search := range searches {
			if f(GetTrimmedLine(ctx), search) {
				// Run the task then stop searching
				return task.Do(ctx)
			}
		}

		// No match then pass on to the next entry
		return a.Do(ctx)
	}
}

func LogTask(s string) Task {
	return func(_ context.Context) error {
		fmt.Println(s)
		return nil
	}
}
