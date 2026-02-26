package macros

import (
	"context"
	"github.com/peter-mount/retep/go/gendoc/document"
	"github.com/peter-mount/retep/go/gendoc/synopsis"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
)

const (
	macroDisabledFlag      = "Macros"
	macroDisabledAfterNext = "MacroNext"
)

var (
	deprecated = regex.New().
		StartOfLine().
		Append("%%DEPRECATED").
		WhiteSpace().EndOfLine().
		MustCompile()
)

func MatchMacros(a task.Task) task.Task {
	return a.
		Then(macroDefinition).
		Then(environmentReference).
		Then(environmentComponent).
		Then(macroDeprecated).
		Then(synopsis.MacroSynopsis).
		Then(MacroListing).
		Match(macroReference, util.HasPrefix, macroReferencePrefix, macroDefinitionPrefix).
		//Match(environmentReference, util.HasPrefix, environmentReferencePrefix).
		// Used to start/stop macro processing.
		Then(macroEnableDisable)
}

const (
	kStartMacro = "%%STARTMACRO"
	kEndMacro   = "%%STOPMACRO"
	kMacroDef   = "%%MACRODEF"
)

var (
	pMacroEnableDisable     int
	macroEnableDisableRegex = regex.New().
		//
		StartOfLine().
		OneOf(&pMacroEnableDisable, kStartMacro, kEndMacro).
		WhiteSpace().
		MustCompile()
)

func macroEnableDisable(ctx context.Context) error {
	st := state.GetState(ctx)
	match := macroEnableDisableRegex.FindStringSubmatch(st.TrimmedLine)
	if match == nil {
		return nil
	}

	var task task.Task

	switch match[pMacroEnableDisable] {
	case kStartMacro:
		task = task.Then(state.Disable(macroDisabledFlag, macroDisabledAfterNext))

	case kEndMacro:
		task = task.Then(state.Enable(macroDisabledFlag))

		// We want the next key but then stop
	case kMacroDef:
		task = task.
			Then(state.Disable(macroDisabledFlag)).
			Then(state.Enable(macroDisabledAfterNext))
	}

	return task.
		Then(st.Consume).
		Do(ctx)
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
		Write(ctx, builder.TeX().
			Paragraph().
			Append("Deprecated").
			End().
			Para())
	return state.Consume(ctx)
}
