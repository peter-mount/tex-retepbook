package debug

import (
	"context"
	"flag"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
)

var (
	pNestType int
	nestRegex = regex.New().OneOf(&pNestType, "(", ")").MustCompile()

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
		if log.CurrentFile != nil {
			log.CurrentFile.LineNo++
		}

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

// LogContext Handle ( ) nesting
func LogContext(a task.Task) task.Task {
	return func(ctx context.Context) error {
		var err error

		found := false
		log := GetLogFile(ctx)
		for _, match := range nestRegex.FindAllStringSubmatch(log.CurrentLine(), -1) {
			found = true

			switch match[pNestType] {
			case "(":
				log.fileStack = append(log.fileStack, log.CurrentFile)
				err = a.Do(ctx)

			case ")":
				if len(log.fileStack) == 0 {
					panic(log.Errorf("Empty File stack: %v", log.CurrentLine()))
				}

				old := log.CurrentFile

				l := len(log.fileStack) - 1
				log.CurrentFile = log.fileStack[l]
				log.fileStack = log.fileStack[:l]

				if *verbose && old != nil && old != log.CurrentFile {
					log.Printf("Exiting %s", util.StripCWD(old.FileName))
				}

				err = a.Do(ctx)

			default:
				err = a.Do(ctx)
			}

			if err != nil {
				break
			}
		}

		if err == nil && !found {
			err = a.Do(ctx)
		}

		return err
	}
}
