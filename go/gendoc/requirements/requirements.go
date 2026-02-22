package requirements

import (
	"github.com/peter-mount/retep/go/util"
	"sort"
	"strings"
)

type Requirements struct {
	PackageName      string
	packages         map[string]Requirement
	requirementsType Type
	ClassOptions     []string // Options passed
}

type Type uint8

const (
	TypeUnknown = iota
	TypeClass
	TypePackage
)

func (r *Requirements) Type() string {
	switch r.requirementsType {
	case TypeUnknown:
		return ""
	case TypeClass:
		return "class"
	case TypePackage:
		return "package"
	default:
		return ""
	}
}

func (r *Requirements) IsEmpty() bool { return r == nil || len(r.packages) == 0 }

func (r *Requirements) Requirements() []Requirement {
	a := util.MapValues(r.packages)

	sort.SliceStable(a, func(i, j int) bool {
		return strings.ToLower(a[i].Package) < strings.ToLower(a[j].Package)
	})

	return a
}

func (r *Requirements) ForEach(f func(req Requirement) error) {
	if r.IsEmpty() {
		return
	}

	_ = util.ForEachEntry(r.Requirements(), f)
}

type Requirement struct {
	Package  string   // package name
	Options  []string // Options passed
	Required bool     // true then \RequirePackage, false \usepackage
}

var (
	requirements = make(map[string]*Requirements)
)

func GetOrCreate(pkg string) *Requirements {
	m, exists := requirements[pkg]
	if !exists {
		m = &Requirements{
			PackageName: pkg,
			packages:    make(map[string]Requirement),
		}
		requirements[pkg] = m
	}
	return m
}

func AddRequirement(pkg string, req Requirement) {
	m := GetOrCreate(pkg)
	m.packages[req.Package] = req
}

func Get(pkg string) *Requirements {
	return requirements[pkg]
}

// PackageDefined returns true if a package has been defined, e.g. has packages
func PackageDefined(pkg string) bool {
	_, exists := requirements[pkg]
	return exists
}
