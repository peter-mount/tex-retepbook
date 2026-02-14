package requirements

import (
	"context"
	"fmt"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"strings"
)

var (
	packageDefPattern = regex.
				New().
				OneOf(&pMacroName, util.RequirePackage, util.UsePackage, util.ProvidesPackage, util.ProvidesClass).
				OptionalSquare(&pPackageOptions).
				Brace(&pPackageName).
				OptionalSquare(&pClassOptions).
				MustCompile()

	pMacroName      int // Macro performing the definition
	pPackageOptions int // [options} without [ ]
	pPackageName    int // Package Name
	pClassOptions   int // [options} without [ ]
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
		macroName := m[pMacroName]
		packageName := m[pPackageName]

		switch macroName {
		case util.RequirePackage, util.UsePackage:
			AddRequirement(state.PackageName,
				Requirement{
					Package:  packageName,
					Required: macroName == util.RequirePackage,
					Options:  util.Split(m[pPackageOptions], ","),
				})

		case util.ProvidesClass:
			reqs := GetOrCreate(state.PackageName)
			reqs.requirementsType = TypeClass
			reqs.ClassOptions = util.Split(m[pClassOptions], ",")

		case util.ProvidesPackage:
			reqs := GetOrCreate(state.PackageName)
			reqs.requirementsType = TypePackage
		}

		r := Get(state.PackageName)
		fmt.Printf("%s: %s: %s\n%v\n\n",
			state.PackageName,
			macroName,
			r.PackageName,
			r.Requirements(),
		)
	}

	return nil
}
