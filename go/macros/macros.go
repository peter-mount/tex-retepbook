package macros

import (
	"context"
	"github.com/peter-mount/retep/go/regex"
	"github.com/peter-mount/retep/go/util"
)

func MacroDefinitionsPhase1(a util.Task) util.Task {
	return a.Then(func(_ context.Context) error {
		regex.RegisterRegexImpl(&regex.RegexMacro{Regex: macroPrivRegDef, Impl: macroDefinition, MustContain: "@"})
		regex.RegisterRegexImpl(&regex.RegexMacro{Regex: macroPubRegDef, Impl: macroDefinition})
		return nil
	})
}

func MatchMacros(a util.Task) util.Task {
	return a.
		Match(macroReference, util.HasPrefix, macroReferencePrefix, macroDefinitionPrefix).
		Match(environmentReference, util.HasPrefix, environmentReferencePrefix)
}
