package task

import (
	"context"
	"github.com/peter-mount/retep/go/util"
	"github.com/spf13/cobra"
)

const (
	commandKey     = "CommandKey"
	commandArgsKey = "CommandArgsKey"
)

// RunCommand returns a function that can be set into cobra.Command's RunE field so that the Task will be executed
// when the command runs.
func (a Task) RunCommand() func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()
		ctx = context.WithValue(ctx, commandKey, cmd)
		ctx = context.WithValue(ctx, commandArgsKey, args)
		return a.Do(ctx)
	}
}

func GetCommand(ctx context.Context) *cobra.Command {
	if c, ok := ctx.Value(commandKey).(*cobra.Command); ok {
		return c
	}
	return nil
}

func GetCommandArgs(ctx context.Context) util.List[string] {
	var l util.List[string]
	if c, ok := ctx.Value(commandArgsKey).([]string); ok {
		l.AddAll(c, nil)
	}
	return l
}
