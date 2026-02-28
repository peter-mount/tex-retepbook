package auxfile

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/debug/report"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"os"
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
	labels   util.StringMap[util.List[*Label]]    // map of label definitions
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
			// Ensure the toc group is present with tocTitle always being first
			report: report.GetReport(ctx).
				Group(tocGroup).
				SortWith(report.PrefixedSorter(tocTitle)).
				End(),
		}

		defer aux.Close()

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

func (a *Aux) Close() {
	a.closeToc()

	a.report.
		Put("aux", a).
		// References
		Group("referenceIssues").
		//
		AddDataSet().
		FullWidth().
		Template("duplicatedLabels").
		Class("duplicatedLabels").
		Title("Duplicated Labels").
		GroupBy("Label").
		Blank("Label").
		Style("Section").CellWidth(6).End().
		Style("Page").AlignRight().CellWidth(6).End().
		ExcludeDuplicate("Section", "Page").
		Merge("Page", ", ", "Section").
		Blank("Text").
		Style("Type").CellWidth(5).End().
		Consume(a.duplicatedLabels).
		Build().
		End().
		//
		Group("references").
		AddDataSet().
		FullWidth().
		Template("duplicatedLabels").
		Class("duplicatedLabels").
		Title("Declared Labels").
		GroupBy("Label").
		Blank("Label").
		Style("Section").CellWidth(6).End().
		Style("Page").AlignRight().CellWidth(4).End().
		Blank("Text").
		Blank("Type").
		Style("Type").CellWidth(5).End().
		Consume(a.labelList).
		Build().
		End()
}

func (a *Aux) Printf(f string, args ...any) {
	fmt.Printf("%05d ", a.lineNo)
	fmt.Printf(f, args...)
	fmt.Println()
}

func (a *Aux) scanAux(task2 task.Task) task.Task {
	return func(ctx context.Context) error {
		err := state2.GetGlobalState(ctx).
			OpenFileLines(a.fileName,
				func(lineNo int, line string) error {
					a.lineNo = lineNo
					a.line = line
					return task2.Do(ctx)
				})
		if os.IsNotExist(err) {
			fmt.Printf("Aux file %s not found\n", a.fileName)
			err = nil
		}
		return err
	}
}
