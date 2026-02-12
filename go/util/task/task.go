package task

import (
	"context"
	"errors"
	"fmt"
	state2 "github.com/peter-mount/retep/go/state"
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
			if err == StopTask {
				return nil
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

type Matcher func(string, string) bool

func (a Task) Match(task Task, f Matcher, searches ...string) Task {
	return func(ctx context.Context) error {
		err := a.Do(ctx)
		if err != nil {
			return err
		}

		state := state2.GetState(ctx)

		for _, search := range searches {
			if f(state.TrimmedLine, search) {
				// Run the util then stop searching
				err = task.Do(ctx)
				if err == nil {
					err = StopTask
				}
				return err
			}
		}

		return nil
	}
}

func (a Task) EndMatch() Task {
	return func(ctx context.Context) error {
		err := a.Do(ctx)
		if IsStop(err) {
			return nil
		}
		return err
	}
}

func LogTask(s string) Task {
	return func(_ context.Context) error {
		fmt.Println(s)
		return nil
	}
}

var (
	StopTask  = errors.New("stop")
	AbortTask = errors.New("abort")
)

func IsAbort(err error) bool {
	return errors.Is(err, AbortTask)
}

func IsStop(err error) bool {
	return errors.Is(err, StopTask)
}
