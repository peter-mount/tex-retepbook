package debug

import (
	"context"
	"flag"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
)

var (
	pCounterName int
	pCounterType int
	pCounterSeq  int
	counterRegex = regex.New().
		// Handles /macro=/count1234 which defines the internal counter id for that counter.
		StartOfLine().
		// counter name
		Group(&pCounterName).Append(`\\[a-zA-Z@]+`).End().
		Append(`=`).
		// Type, e.g. \count \dimen etc
		Group(&pCounterType).Append(`\\[a-zA-Z@]+`).End().
		// Sequence number for that type
		Group(&pCounterSeq).Append(`[0-9]+`).End().
		EndOfLine().
		MustCompile()

	counterFlag = flag.Bool("counters", false, "Show TeX counter use")
)

func Counters(ctx context.Context) error {
	log := GetLogFile(ctx)

	if match := counterRegex.FindStringSubmatch(log.LineBuffer.CurrentLine()); match != nil {
		name, cType, seq := match[pCounterName], match[pCounterType], match[pCounterSeq]

		log.counters.Increment(cType)

		if *counterFlag {
			log.Printf("Counter %s = %s %s", name, cType, seq)
		}
		return task.StopTask
	}

	return nil
}
