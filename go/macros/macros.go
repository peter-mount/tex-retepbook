package macros

import (
	"context"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
)

func MatchMacrosPhase1(a task.Task) task.Task {
	return a.Then(func(ctx context.Context) error {
		return nil
	})
}

func MatchMacros(a task.Task) task.Task {
	return a.
		Then(macroDefinition).
		Match(macroReference, util.HasPrefix, macroReferencePrefix, macroDefinitionPrefix).
		Match(environmentReference, util.HasPrefix, environmentReferencePrefix)
}
