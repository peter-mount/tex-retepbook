package debug

import (
	"context"
	"flag"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"strings"
)

var (
	pErrorText  int
	pErrorLine  int
	pErrorText2 int
	errorRegex  = regex.New().
			StartOfLine().
			Append(`!`).WhiteSpace().
			Group(&pErrorText).Append(`.+`).End().
			Append(`l\.`).
			Group(&pErrorLine).Append(`[0-9]+`).End().
			WhiteSpace().
			Group(&pErrorText2).Append(`.+`).End().
			EndOfLine().
			MustCompile()

	errorFlag = flag.Bool("error", false, "Show errors")
)

func DebugError(ctx context.Context) error {
	log := GetLogFile(ctx)

	startNo, errorMessage := log.FindLast(errorRegex)
	if startNo == LineNotFound {
		return nil
	}

	msg := []string{errorMessage[pErrorText]}
	msg = append(msg, log.GetLines(startNo+1, LogBufferSize)...)

	if *errorFlag {
		log.Printf("Error in line %s: %s\n%s\n", errorMessage[pErrorLine], errorMessage[pErrorText2], strings.Join(msg, "\n"))
	}

	log.IncrementCounter("Errors")
	log.Clear()
	return task.StopTask
}
