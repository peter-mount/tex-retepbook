package nomencl

import (
	"context"
	"github.com/peter-mount/retep/go/debug/report"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"os"
)

const (
	nomenclKey = "Nomencl"
)

type Nomencl struct {
	global   *state2.GlobalState           // Global state
	fileName string                        // Primary jobname.nlo file
	file     *state2.File                  // the .nlo *File
	lineNo   int                           // current line number in .aux
	line     string                        // current line in .aux
	nomencl  util.StringMap[*NomenclEntry] // map of entries
}

func GetNomencl(ctx context.Context) *Nomencl {
	if a, ok := ctx.Value(nomenclKey).(*Nomencl); ok {
		return a
	}
	return nil
}

func ScanNomenclFile(nextTask task.Task) task.Task {
	return func(ctx context.Context) error {
		state := state2.GetState(ctx)
		global := state2.GetGlobalState(ctx)

		fileName := util.ReplaceExt(state.FileName, ".nlo")
		aux := &Nomencl{
			fileName: fileName,
			file:     global.GetFile(fileName),
			global:   global,
		}

		defer aux.Close(ctx)

		return task.Of().
			Then(newToc).
			Using(aux.scanNomencl).
			// One all done then proceed to the original task
			Then(nextTask).
			Do(context.WithValue(ctx, nomenclKey, aux))
	}
}

func (a *Nomencl) Close(ctx context.Context) {
	report.GetReport(ctx).
		Put("aux", a).
		// References
		Group("toc").
		AddDataSet().
		FullWidth().
		Template("stringMultiRow").
		Class("nomenclature").
		Title("Nomenclature").
		Header("G").
		Header("Sort Key").
		Header("Legend").
		Header("Description").
		Consume(a.generateNomencl).
		Build().
		End()
}

func (a *Nomencl) scanNomencl(task2 task.Task) task.Task {
	return func(ctx context.Context) error {
		err := state2.GetGlobalState(ctx).
			OpenFileLines(a.fileName,
				func(lineNo int, line string) error {
					a.lineNo = lineNo
					a.line = line
					return task2.Do(ctx)
				})
		// Handles index file not existing, which is fine
		if os.IsNotExist(err) && a.lineNo < 1 {
			return nil
		}
		return err
	}
}
