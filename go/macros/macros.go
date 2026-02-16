package macros

import (
	"context"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
)

const (
	macroDisabledFlag      = "Macros"
	macroDisabledAfterNext = "MacroNext"
)

func MatchMacrosPhase1(a task.Task) task.Task {
	return a.Then(func(ctx context.Context) error {
		return nil
	})
}

func MatchMacros(a task.Task) task.Task {
	return a.
		Then(macroDefinition).
		Then(environmentReference).
		Then(environmentComponent).
		Match(macroReference, util.HasPrefix, macroReferencePrefix, macroDefinitionPrefix).
		//Match(environmentReference, util.HasPrefix, environmentReferencePrefix).
		// Used to start/stop macro processing.
		Match(
			// Disable all flags, e.g. default mode
			state.Disable(macroDisabledFlag, macroDisabledAfterNext),
			util.Equals, "%%STARTMACRO").
		Match(
			// Disable operations
			state.Enable(macroDisabledFlag),
			util.Equals, "%%STOPMACRO").
		Match(
			// We want the next key but then stop
			task.Of(
				state.Disable(macroDisabledFlag),
				state.Enable(macroDisabledAfterNext),
			),
			util.Equals, "%%MACRODEF")
}

// pgfKeyDisableNext disables processing if after next is true
func macroDisableNext(ctx context.Context) {
	state := state.GetState(ctx)
	if state.IsBool(macroDisabledAfterNext) {
		state.SetBool(macroDisabledFlag, true)
		state.SetBool(macroDisabledAfterNext, false)
	}
}
