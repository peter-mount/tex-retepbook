package document

import (
	"context"
	"fmt"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"regexp"
	"sort"
	"strings"
)

type Requirement struct {
	Package  string   // package name
	Options  []string // Options passed
	Required bool     // true then \RequirePackage, false \usepackage
}

var (
	requirements = make(map[string]map[string]Requirement)
)

func AddRequirement(pkg string, req Requirement) {
	m, exists := requirements[pkg]
	if !exists {
		m = make(map[string]Requirement)
		requirements[pkg] = m
	}
	m[req.Package] = req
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
	state := state2.GetState(ctx)

	matches := requirePackagePattern.FindAllStringSubmatch(state.RawLine, -1)
	if len(matches) == 0 {
		matches = requirePackagePattern2.FindAllStringSubmatch(state.RawLine, -1)
	}

	for _, m := range matches {
		switch len(m) {
		// \RequirePackage{name}
		case 3:
			AddRequirement(state.PackageName,
				Requirement{
					Package:  m[2],
					Required: m[1] == requirePackageTrue,
				})
		// \RequirePackage[options]{name}
		case 4:
			AddRequirement(state.PackageName,
				Requirement{
					Package:  m[3],
					Options:  strings.Split(m[2], ","),
					Required: m[1] == requirePackageTrue,
				})
		}
	}

	return nil
}

var (
	requirePackageTrue     = `RequirePackage`
	requirePackageFalse    = `usepackage`
	requirePackagePrefix   = `\\(` + requirePackageTrue + `|` + requirePackageFalse + `)`
	requirePackagePattern  = regexp.MustCompile(requirePackagePrefix + util.BraceCapturePattern)
	requirePackagePattern2 = regexp.MustCompile(requirePackagePrefix + util.SquareCapturePattern + util.BraceCapturePattern)
)

func ShortRequirementTable(w *util.Writer, packageName string, reqs []Requirement) {
	if len(reqs) == 0 {
		return
	}

	b := builder.TeX().
		TableWide("Requirements for "+packageName, "tab:src:"+packageName+":requirements").
		TabularStar(
			`\textwidth`,
			builder.TabularPosDefault,
			builder.ColDef().P("3cm").Left().SepFill()).
		NL().
		TopRule().NL().
		Append("Package").TabCellBreak().Append("Options").TabRowEnd().
		MidRule().NL().
		// Table content
		Using(func(b builder.Builder) builder.Builder {
			requirementTableRows(b, reqs)
			return b
		}).
		// End the tabular
		BottomRule().NL().
		End().NL().
		// End the table
		End().NL()

	w.Writeln(b.Build())
}

func LongRequirementTable(w *util.Writer, packageName string, reqs []Requirement) {
	fmt.Printf("\n**** %s   %d\n\n", packageName, len(reqs))
	if len(reqs) == 0 {
		return
	}

	b := builder.TeX().
		ClearPage().
		LongTable(
			builder.ColDef().P("3cm").Left().SepFill(),
			"Requirements for "+packageName,
			"tab:src:"+packageName+":requirements").
		// Headers
		Hline().NL().
		Append("Package").TabCellBreak().Append("Options").TabRowEnd().Hline().NL().
		EndFirstHead().NL().
		Hline().NL().
		Append("Package").TabCellBreak().Append("Options").TabRowEnd().Hline().NL().
		EndHead().NL().
		// Footers
		Hline().
		EndFoot().NL().
		Hline().
		EndLastFoot().NL().
		// Table content
		Using(func(b builder.Builder) builder.Builder {
			requirementTableRows(b, reqs)
			return b
		}).
		// End the table
		End().NL()

	w.Writeln(b.Build())
}

func requirementTableRows(b builder.Builder, reqs []Requirement) {
	for _, req := range reqs {
		// Ensure we run the loop once
		if len(req.Options) == 0 {
			req.Options = []string{""}
		}

		first := true
		for _, opt := range req.Options {
			opt = strings.TrimSpace(opt)
			if first || opt != "" {
				if first {
					first = false
					if !req.Required {
						b.ItShape()
					}
					b.Append(req.Package).
						IndexMacro("", req.Package, "")
				}

				b.TabCellBreak().Append(opt).TabRowEnd().NL()
			}
		}
	}
}
