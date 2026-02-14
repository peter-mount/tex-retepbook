package requirements

import (
	"context"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"strings"
)

var (
	packageDefPattern = regex.
				New().
				OneOf(&packageDefPatternMacroName, util.RequirePackage, util.UsePackage, util.ProvidesPackage, util.ProvidesClass).
				OptionalSquare(&packageDefPatternPackageOptions).
				Brace(&packageDefPatternPackageName).
				OptionalSquare(&packageDefPatternClassOptions).
				MustCompile()

	packageDefPatternMacroName      int // Macro performing the definition
	packageDefPatternPackageOptions int // [options} without [ ]
	packageDefPatternPackageName    int // Package Name
	packageDefPatternClassOptions   int // [options} without [ ]
)

func RequirePackage(ctx context.Context) error {
	state := state2.GetState(ctx)

	// Take upto and excluding any comment
	line := strings.SplitN(state.TrimmedLine, "%", 2)

	matches := packageDefPattern.FindAllStringSubmatch(line[0], -1)
	if len(matches) == 0 {
		return nil
	}

	for _, m := range matches {
		macroName := m[packageDefPatternMacroName]
		packageName := m[packageDefPatternPackageName]

		switch macroName {
		case util.RequirePackage, util.UsePackage:
			AddRequirement(state.PackageName,
				Requirement{
					Package:  packageName,
					Required: macroName == util.RequirePackage,
					Options:  util.Split(m[packageDefPatternClassOptions], ","),
				})

		case util.ProvidesClass:
			reqs := GetOrCreate(state.PackageName)
			reqs.requirementsType = TypeClass
			reqs.ClassOptions = util.Split(m[packageDefPatternPackageOptions], ",")

		case util.ProvidesPackage:
			reqs := GetOrCreate(state.PackageName)
			reqs.requirementsType = TypePackage
		}
	}

	return nil
}
