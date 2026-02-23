package auxfile

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/debug/report"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"strconv"
)

const (
	auxKey   = "AuxFile"
	tocGroup = "toc"
)

// Aux represents the .auxfile file
type Aux struct {
	global   *state2.GlobalState                  // Global state
	report   report.Report                        // Report
	fileName string                               // Primary jobname.aux file
	file     *state2.File                         // the .aux *File
	lineNo   int                                  // current line number in .aux
	line     string                               // current line in .aux
	Labels   util.StringMap[util.List[*Label]]    // map of label definitions
	toc      util.StringMap[util.List[*TocEntry]] // map of toc's
}

func (a *Aux) FileName() string {
	return a.fileName
}

func (a *Aux) LineRef(i int) string {
	return util.Join(":", a.fileName, strconv.Itoa(i))
}

func (a *Aux) LineNo() int {
	return a.lineNo
}

func (a *Aux) Line() string {
	return a.line
}

func GetAux(ctx context.Context) *Aux {
	if a, ok := ctx.Value(auxKey).(*Aux); ok {
		return a
	}
	return nil
}

func ScanAuxFile(nextTask task.Task) task.Task {
	return func(ctx context.Context) error {
		state := state2.GetState(ctx)
		global := state2.GetGlobalState(ctx)

		fileName := util.ReplaceExt(state.FileName, ".aux")
		aux := &Aux{
			fileName: fileName,
			file:     global.GetFile(fileName),
			global:   global,
			// Ensure the toc group is present with "toc" always being first
			report: report.GetReport(ctx).
				Group(tocGroup).
				SortWith(report.PrefixedSorter("toc")).
				End(),
		}

		defer aux.Close(ctx)

		return task.Of().
			// Tasks to scan aux file
			Then(newlabel).
			Then(newToc).
			Using(aux.scanAux).
			// One all done then proceed to the original task
			Then(nextTask).
			Do(context.WithValue(ctx, auxKey, aux))
	}
}

func (a *Aux) Close(ctx context.Context) {
	g := a.report.Group(tocGroup)
	_ = a.toc.ForEach(func(k string, v util.List[*TocEntry]) error {
		g.Add(util.NewDataSet(v, "toc", "toc", k))
		return nil
	})

	a.report.
		Put("aux", a).
		// References
		Put("duplicatedLabels", util.NewDataSet(a.DuplicatedLabels(),
			"duplicatedLabels",
			"duplicatedLabels",
			"Duplicated Labels",
			duplicatedLabelsColumns...))
}

func (a *Aux) Printf(f string, args ...any) {
	fmt.Printf("%05d ", a.lineNo)
	fmt.Printf(f, args...)
	fmt.Println()
}

func (a *Aux) scanAux(task2 task.Task) task.Task {
	return func(ctx context.Context) error {
		return state2.GetGlobalState(ctx).
			OpenFileLines(a.fileName,
				func(lineNo int, line string) error {
					a.lineNo = lineNo
					a.line = line
					return task2.Do(ctx)
				})
	}
}
