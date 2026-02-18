package synopsis

import (
	"context"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util/task"
)

type command struct {
	lineNo   int       // line number
	line     string    // trimmed line definition
	synopsis *Synopsis // Containing synopsis
	weight   int       // the weight used by sortCommands()
}

func (c *command) run(ctx context.Context) error {
	// Set the state with the stored line
	state := state.GetState(ctx)
	state.LineNo = c.lineNo
	state.SetLine(c.line)
	task.SetMatchContext(c.line, ctx)

	if match := synopsisEntry.FindStringSubmatch(c.line); match != nil {
		return c.synopsis.macroSynopsisEntry(ctx, match)
	}

	if match := synopsisEntry2.FindStringSubmatch(c.line); match != nil {
		return c.synopsis.macroSynopsisEntry2(ctx, match)
	}

	// Should never be reached
	return state.Errorf("Invalid content processing synopsis\n%s", c.line)
}
