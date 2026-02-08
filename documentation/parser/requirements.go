package parser

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type Requirement struct {
	Package  string // package name
	Options  string // Options passed
	Required bool   // true then \RequirePackage, false \usepackage
}

var (
	requirements = make(map[string]map[string]Requirement)
)

func AddRequirement(pkg string, req Requirement) {
	// Ensure we have some spacing between options
	req.Options = strings.ReplaceAll(req.Options, ",", "\\newline ")

	m, exists := requirements[pkg]
	if !exists {
		m = make(map[string]Requirement)
		requirements[pkg] = m
	}
	m[req.Package] = req
	fmt.Printf("Requirement %s: %q %q %v\n",
		pkg,
		req.Package, req.Options, req.Required)
}

func GetRequirements(pkg string) []Requirement {
	var r []Requirement

	if m, exists := requirements[pkg]; exists {
		for _, v := range m {
			r = append(r, v)
		}

		sort.SliceStable(r, func(i, j int) bool {
			return r[i].Package < r[j].Package
		})
	}

	return r
}

// PackageDefined returns true if a package has been defined, e.g. has requirements
func PackageDefined(pkg string) bool {
	_, exists := requirements[pkg]
	return exists
}

func RequirePackage(ctx context.Context) error {
	state := GetState(ctx)
	line := GetLine(ctx)

	matches := requirePackagePattern.FindAllStringSubmatch(line, -1)
	if len(matches) == 0 {
		matches = requirePackagePattern2.FindAllStringSubmatch(line, -1)
	}

	for _, m := range matches {
		switch len(m) {
		// \RequirePackage{name}
		case 3:
			AddRequirement(state.PackageName,
				Requirement{Package: m[2], Required: m[1] == requirePackageTrue})
		// \RequirePackage[options]{name}
		case 4:
			AddRequirement(state.PackageName,
				Requirement{Package: m[3], Options: m[2], Required: m[1] == requirePackageTrue})
		}
	}

	return nil
}

var (
	requirePackageTrue     = `RequirePackage`
	requirePackageFalse    = `usepackage`
	requirePackagePrefix   = `\\(` + requirePackageTrue + `|` + requirePackageFalse + `)`
	requirePackagePattern  = regexp.MustCompile(requirePackagePrefix + BracePattern)
	requirePackagePattern2 = regexp.MustCompile(requirePackagePrefix + SquarePattern + BracePattern)
)
