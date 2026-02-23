package idxfile

import (
	"context"
	"github.com/peter-mount/retep/go/debug/report"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"os"
)

const (
	idxKey         = "IndexAux"
	indicesGroup   = "indices"
	mainIndexTitle = "Main Index"
)

type Index struct {
	fileName       string                // Primary jobname.idx file
	state          *state2.State         // State
	global         *state2.GlobalState   // Global state
	report         report.Report         // Report
	indices        util.StringMap[*File] // Map if index files
	curLineNo      int                   // current line number
	curLine        string                // current line being processed
	mainIndexTitle string                // Title of main index
}

func (i *Index) AddEntry(e *Entry) {
	f := i.indices.PutIfAbsent(e.Name, i.NewFile)
	f.entries.Add(e)
}

func GetIndex(ctx context.Context) *Index {
	if a, ok := ctx.Value(idxKey).(*Index); ok {
		return a
	}
	return nil
}

func ScanIdxFiles(nextTask task.Task) task.Task {
	return func(ctx context.Context) error {
		state := state2.GetState(ctx)

		idx := &Index{
			fileName: util.ReplaceExt(state.FileName, ".idx"),
			state:    state,
			global:   state2.GetGlobalState(ctx),
			// Ensure we have the job name as the main index
			report: report.GetReport(ctx).
				Group(indicesGroup).
				SortWith(report.PrefixedSorter(mainIndexTitle)).
				End(),
		}
		defer idx.Close(ctx)

		return task.Of().
			Then(parseIndexEntry).
			Using(scanIndex).
			// One all done then proceed to the original task
			Then(nextTask).
			Do(context.WithValue(ctx, idxKey, idx))
	}
}

func scanIndex(task2 task.Task) task.Task {
	return func(ctx context.Context) error {
		idx := GetIndex(ctx)

		err := state2.GetGlobalState(ctx).
			OpenFileLines(idx.fileName,
				func(lineNo int, line string) error {
					idx.curLineNo = lineNo
					idx.curLine = line
					return task2.Do(ctx)
				})
		// Handles index file not existing, which is fine
		if os.IsNotExist(err) && idx.curLineNo < 1 {
			return nil
		}
		return err
	}
}

func (i *Index) Close(ctx context.Context) {
	i.closeIndex()

	report.GetReport(ctx).
		Put("idx", i)
}
