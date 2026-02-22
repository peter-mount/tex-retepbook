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
			Put("title", "TeX Debug").
			Put("nav", "debugNav").
			Put("body", "debugBody").
			Put("backMatter", "blank")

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
					Put("auxFiles", global.GetFiles()).
					execute(w)
			})
		}
		return err
		/*
				Group("Errors/Warnings").
				AlternateSection("Error breakdown", log.reportErrorBreakdown).
				AlternateSection("Reported Errors", log.reportErrors).
				AlternateSection("Reported Warnings", log.reportWarnings).
				//
				Group("Statistics").
				// Stats now in nav bar
				//CounterSection("Statistics", "Stat", log.stats, report.CounterNone).
				CounterSection("LaTeX Counters", "Counter", log.counters, report.CounterCount|report.CounterTotal).
				//
				//
				Group("Files").
				CounterSection("File extensions", "Extension", log.fileExtensions, report.CounterCount|report.CounterTotal).
				AlternateSection("Files read", log.reportFiles).
				CounterSection("Files written", "File", log.outputFiles, report.CounterCount)

			//AlternateSection("Package Use", log.reportPackages).

			if util.IsVerbose() {
				fmt.Printf("Generating %s\n", destFile)
			}
			return r.WriteToFile(destFile)
		*/
	}
}
