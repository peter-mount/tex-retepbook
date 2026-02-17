package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
)

const (
	macroDisabledFlag      = "Macros"
	macroDisabledAfterNext = "MacroNext"
	macroNameKey           = "macroNameKey"
)

var (
	deprecated = regex.New().
		StartOfLine().
		Append("%%DEPRECATED").
		WhiteSpace().EndOfLine().
		MustCompile()
)

func MatchMacrosPhase1(a task.Task) task.Task {
	return a.
		Then(environmentReference).
		Then(macroDefinition).
		Match(macroReference, util.HasPrefix, macroReferencePrefix, macroDefinitionPrefix).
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

func MatchMacros(a task.Task) task.Task {
	return a.
		Then(macroDefinition).
		Then(environmentReference).
		Then(environmentComponent).
		Then(macroDeprecated).
		Then(macroSynopsis).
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

func macroDeprecated(ctx context.Context) error {
	state := state.GetState(ctx)

	match := deprecated.FindStringSubmatch(state.TrimmedLine)
	if match == nil {
		return nil
	}

	document.GetDocument(ctx).
		Write(builder.TeX().Paragraph().Append("Deprecated").End().Para())
	return state.Consume(ctx)
}
