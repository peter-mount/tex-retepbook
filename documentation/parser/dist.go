package parser

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

type Distribution struct {
	DocName string  // Path to document being generated
	LineNo  int     // Line number in the final file
	Writer  *Writer // Writer to file
}

func Compile(task Task) Task {
	return func(ctx context.Context) error {
		index := GetIndex(ctx)
		state := GetState(ctx)

		dist := &Distribution{
			DocName: filepath.Join(index.DistDir, filepath.Base(state.FileName)),
		}

		fmt.Printf("Creating: %s\n", dist.DocName)

		var err error
		dist.Writer, err = NewWriter(dist.DocName)
		if err != nil {
			return err
		}
		defer dist.Close()

		// Use AppendLine as we need to include it in line count
		dist.AppendLine(fmt.Sprintf(
			"%% Created from %s at %s",
			state.FileName,
			time.Now().Format(time.RFC1123),
		))

		return task.Do(dist.WithKey(ctx))
	}
}

func (w *Distribution) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "Distribution", w)
}

func GetDistribution(ctx context.Context) *Distribution {
	return ctx.Value("Distribution").(*Distribution)
}

func (w *Distribution) Close() {
	if w.Writer != nil {
		w.Writer.Close()
		w.Writer = nil
	}
}

func (w *Distribution) AppendLine(line string) {
	// We do this than write line so we count any \n as a separate line
	for _, s := range strings.Split(line, "\n") {
		w.Writer.Writeln(s)
		w.LineNo++
	}
}

func (w *Distribution) Append(lines []string) {
	for _, line := range lines {
		w.AppendLine(line)
	}
}
