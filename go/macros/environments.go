package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/index"
	"github.com/peter-mount/retep/go/state"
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
	state := state.GetState(ctx)
	match := environmentReferenceDef.FindStringSubmatch(state.TrimmedLine)
	if match == nil {
		return nil
	}

	envType, macro, reference := match[pEnvType], match[pEnvDefMacro], match[pEndDefReference]

	state.Set(envKey, macro)

	idx := index.GetIndex(ctx)

	b := builder.TeX()

	switch {
	// definition or for backwards compatibility an indexdefinition defines it
	case envType == envDefPrefix,
		reference == util.IndexDefinition:
		idx.DefineMacro(macro)
		b.MiniSec().
			Append(macro).Append(" environment").
			End().
			EnvironmentIndex(macro, util.IndexDefinition)

	default:
		b.EnvironmentIndex(macro, reference)
	}

	if !idx.IsPhase1() {
		document.GetDocument(ctx).Write(b)
	}

	return state.Consume(ctx)
}

func environmentComponent(ctx context.Context) error {
	state := state.GetState(ctx)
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

	document.GetDocument(ctx).Write(b)

	return state.Consume(ctx)
}
