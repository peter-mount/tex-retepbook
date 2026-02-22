package logfile

import (
	"context"
	"strings"
)

func FatalError(ctx context.Context) error {
	log := GetLogFile(ctx)
	line := log.LineBuffer.CurrentLine()

	if strings.Contains(line, "Fatal error") {
		log.stats.Increment(fatalError)
	}

	return nil
}
