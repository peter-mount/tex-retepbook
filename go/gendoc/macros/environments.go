package macros

import (
	"context"
	"github.com/peter-mount/retep/go/gendoc/document"
	synopsis2 "github.com/peter-mount/retep/go/gendoc/synopsis"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
)

const (
	envRefPrefix = "%%REFENVIRONMENT"
	envDefPrefix = "%%DEFENVIRONMENT"
	envBegin     = "%%BEGINENV"
	envEnd       = "%%ENDENV"
	envKey       = "environmentName"
)

var (
	pEnvType                int
	pEnvDefMacro            int
	pEndDefReference        int
	environmentReferenceDef = regex.New().
		//
		StartOfLine().
		OneOf(&pEnvType, envRefPrefix, envDefPrefix).
		WhiteSpace().
		// \Macro src
		Append(`\\?`).
		Group(&pEnvDefMacro).Append(`[a-zA-Z@]+`).End().
		// optional index Reference
		WhiteSpace().
		OptionalGroup(&pEndDefReference).Append(`.+`).End().
		//
		WhiteSpace().EndOfLine().
		MustCompile()

	pBeginEnv int
	beginEnv  = regex.New().
			StartOfLine().
			OneOf(&pBeginEnv, envBegin, envEnd).
			WhiteSpace().EndOfLine().
			MustCompile()
)

func environmentReference(ctx context.Context) error {
	state := state2.GetState(ctx)
	match := environmentReferenceDef.FindStringSubmatch(state.TrimmedLine)
	if match == nil {
		return nil
	}

	envType, macro, reference := match[pEnvType], match[pEnvDefMacro], match[pEndDefReference]

	state.Set(envKey, macro)

	idx := document.GetContent(ctx)

	b := builder.TeX()

	switch {
	// definition or for backwards compatibility an indexdefinition defines it
	case envType == envDefPrefix,
		reference == util.IndexDefinition:
		idx.DefineMacro(macro)

		state.AddSection(b).
			Append(macro).Append(" environment").
			End().
			EnvironmentIndex(macro, util.IndexDefinition)

		macroLabel := util.LabelKey(MacroLabelPrefix, macro)
		state.Set(util.MacroLabelKey, macroLabel)
		state.Set(synopsis2.MacroNameKey, macro)

	default:
		b.EnvironmentIndex(macro, reference)
	}

	document.GetDocument(ctx).Write(ctx, b)

	return state.Consume(ctx)
}

func environmentComponent(ctx context.Context) error {
	state := state2.GetState(ctx)
	match := beginEnv.FindStringSubmatch(state.TrimmedLine)
	if match == nil {
		return nil
	}

	envType, macroName := match[pBeginEnv], state.Get(envKey)

	b := builder.TeX()

	switch {
	// definition or for backwards compatibility an indexdefinition defines it
	case envType == envBegin:
		b.MiniSec().Append(`\begin\{`).Append(macroName).Append(`\}`).End()

	case envType == envEnd:
		b.MiniSec().Append(`\end\{`).Append(macroName).Append(`\}`).End()
	}

	document.GetDocument(ctx).Write(ctx, b)

	return state.Consume(ctx)
}
