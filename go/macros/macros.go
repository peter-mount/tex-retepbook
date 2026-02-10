package macros

import (
	"github.com/peter-mount/retep/go/util"
)

func MatchMacros(a util.Task) util.Task {
	return a.
		Match(macroDefinition, util.HasPrefix, macroDefCmd).
		Match(macroReference, util.HasPrefix, macroReferencePrefix, macroDefinitionPrefix).
		Match(environmentReference, util.HasPrefix, environmentReferencePrefix)
}
