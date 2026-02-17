package task

import (
	"context"
)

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
			if IsStop(err) {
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

type Context func(context.Context) context.Context

func (a Task) With(f Context) Task {
	if f != nil {
		return func(ctx context.Context) error {
			return a.Do(f(ctx))
		}
	}
	return a
}

type Factory func(Task) Task

func (a Task) Using(f Factory) Task {
	if f == nil {
		return a
	}
	return f(a)
}
