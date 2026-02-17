package task

import (
	"context"
)

type Matcher func(string, string) bool

const (
	srcLineKey = "sourceLineKey"
)

type matchContext struct {
	String string
}

func GetMatchContext(ctx context.Context) string {
	if c, ok := ctx.Value(srcLineKey).(*matchContext); ok {
		return c.String
	}
	return ""
}

func SetMatchContext(s string, ctx context.Context) {
	if c, ok := ctx.Value(srcLineKey).(*matchContext); ok {
		c.String = s
	}
}

func WithMatchContext(a Task) Task {
	return func(ctx context.Context) error {
		return a.Do(context.WithValue(ctx, srcLineKey, &matchContext{}))
	}
}

func (a Task) Match(task Task, f Matcher, searches ...string) Task {
	return func(ctx context.Context) error {
		err := a.Do(ctx)
		if err != nil {
			return err
		}

		for _, search := range searches {
			if f(GetMatchContext(ctx), search) {
				//Run the util then stop searching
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
