package synopsis

import (
	"context"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util/task"
)

type synopsisCommand struct {
	lineNo int    // line number
	line   string // trimmed line definition
}

func (c *synopsisCommand) run(ctx context.Context) error {
	// Set the state with the stored line
	state := state.GetState(ctx)
	state.LineNo, state.RawLine, state.TrimmedLine = c.lineNo, c.line, c.line
	task.SetMatchContext(c.line, ctx)

	if match := synopsisEntry.FindStringSubmatch(c.line); match != nil {
		return macroSynopsisEntry(ctx, match)
	}

	if match := synopsisEntry2.FindStringSubmatch(c.line); match != nil {
		return macroSynopsisEntry2(ctx, match)
	}

	// Should never be reached
	return state.Errorf("Invalid content processing synopsis\n%s", c.line)
}
