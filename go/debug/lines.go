package debug

import (
	"context"
	"flag"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
)

var (
	pNestType int
	pFileName int
	nestRegex = regex.New().
		//
		OneOf(&pNestType, "(", ")").
		OptionalGroup(&pFileName).
		Append(`\.?/`).
		Append(`[-0-9a-zA-Z/_\.]+`).
		End(). // filename group
		MustCompile()

	verbose = flag.Bool("v", false, "Verbose")
)

// AddLogLine adds the current line to LogFile, handling joining wrapped lines
func AddLogLine(a task.Task) task.Task {
	return func(ctx context.Context) error {
		state := state2.GetState(ctx)
		line := state.RawLine

		log := GetLogFile(ctx)

		// Count line number
		log.logLineCount++

		// If concatNext is true then we append it to the last line in the buffer.
		// This unwraps the log file
		if log.concatNext {
			l := len(log.lines) - 1
			log.lines[l] = log.lines[l] + line
		} else {
			// Not set then append to the buffer as a new line
			log.lines = append(log.lines, state.RawLine)

			// Keep last LogBufferSize lines in memory
			for len(log.lines) > LogBufferSize {
				log.lines = log.lines[1:]
			}
		}

		// Now set concatNext if the current line was wrapped and if so then we wait for the next one
		log.concatNext = len(line) >= 79
		if log.concatNext {
			return nil
		}

		return a.Do(ctx)
	}
}
