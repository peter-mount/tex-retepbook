package debug

import (
	"context"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
)

var (
	pOutputFileName int
	outputFileRegex = regex.New().
			StartOfLine().
			Append(`\\openout[0-9]+`).
			WhiteSpace().Append("=").WhiteSpace().
			Append("\\`").
			Group(&pOutputFileName).Append(`[-0-9a-zA-z_\.]+`).End().
			Append(`'`).
			MustCompile()
)

func OutputFiles(ctx context.Context) error {
	log := GetLogFile(ctx)

	if match := outputFileRegex.FindStringSubmatch(log.CurrentLine()); match != nil {
		log.outputFiles.Increment(match[pOutputFileName])
		return task.StopTask
	}

	return nil
}
