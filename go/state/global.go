package state

import (
	"context"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"github.com/spf13/cobra"
)

type GlobalState struct {
	files util.StringMap[*File]
	cmd   *cobra.Command
	args  util.List[string]
}

func NewGlobalState(a task.Task) task.Task {
	return func(ctx context.Context) error {
		global := &GlobalState{
			cmd:  task.GetCommand(ctx),
			args: task.GetCommandArgs(ctx),
		}

		defer global.Close()

		return a.Do(global.WithKey(ctx))
	}
}

func (s *GlobalState) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "GlobalState", s)
}

func GetGlobalState(ctx context.Context) *GlobalState {
	return ctx.Value("GlobalState").(*GlobalState)
}

func (s *GlobalState) Close() {
}

func (s *GlobalState) GetCommand() *cobra.Command {
	return s.cmd
}

func (s *GlobalState) ForEachArg(f func(string) error) error {
	return s.args.ForEach(f)
}
