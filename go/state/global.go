package state

import (
	"context"
	"github.com/peter-mount/retep/go/util/task"
)

type GlobalState struct {
}

func NewGlobalState(task task.Task) task.Task {
	return func(ctx context.Context) error {
		global := &GlobalState{}

		defer global.Close()

		return task.Do(global.WithKey(ctx))
	}
}

func (i *GlobalState) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "GlobalState", i)
}

func GetGlobalState(ctx context.Context) *GlobalState {
	return ctx.Value("GlobalState").(*GlobalState)
}

func (i *GlobalState) Close() {
}
