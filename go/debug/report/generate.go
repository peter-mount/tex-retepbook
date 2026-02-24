package report

import (
	"context"
	"errors"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/task"
	"io"
)

func Manager(a task.Task) task.Task {
	return func(ctx context.Context) error {
		rep := newReport()

		// Allow tasks access to the report to feed in information
		if err := a.Do(rep.withKey(ctx)); err != nil {
			return err
		}

		global := state2.GetGlobalState(ctx)
		state := state2.GetState(ctx)

		rep.Put("state", state).
			Put("title", "Job "+state.PackageName)

		destFile := rep.Get("logfile").(string)
		if destFile == "" {
			return errors.New("key logfile undefined")
		}
		destFile = util.ReplaceExt(destFile, ".html")
		destFile = util.AbsPath(destFile)

		// Generate the report twice so the .html file appears in the list with the file size hopefully correct
		var err error
		for pass := 0; err == nil && pass < 2; pass++ {
			global.RefreshFile(destFile)
			err = global.CreateFile(destFile, func(w io.Writer) error {
				return rep.
					Group("files").
					AddDataSet().
					FullWidth().
					Template("stringMultiRow").
					Class("auxFileTable").
					Title("Aux Files").
					Header("Aux File").
					Style("Lines").AlignRight().CellWidth(5).End().
					Style("Bytes").AlignRight().CellWidth(5).End().
					Style("Timestamp").CellWidth(11).End().
					Style("Type").CellWidth(5).End().
					Consume(global.GetFiles).
					Build().
					//Add(dataset.NewDataSet(global.GetFiles(), "auxFileTable", "auxFileTable", "Aux Files")).
					End().
					execute(w)
			})
		}
		return err
	}
}
