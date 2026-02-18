package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
)

const (
	tableKey = "tableKey"
)

var (
	pTableEnv  int
	tableRegex = regex.New().
		//
		StartOfLine().WhiteSpace().OneOf(nil, `%%%`, `%%`).WhiteSpace().
		OneOf(&pTableEnv, `TABLE`, `FIGURE`).
		MustCompile()

	tableEndRegex = regex.New().
		//
		StartOfLine().WhiteSpace().OneOf(nil, `%%%`, `%%`).WhiteSpace().
		Append(`END`).
		MustCompile()

	pTableLine     int
	tableLineRegex = regex.New().
		//
		StartOfLine().WhiteSpace().OneOf(nil, `%%%`, `%%`).
		Group(&pTableLine).Append(`.+`).End().
		EndOfLine().
		MustCompile()
)

func MacroTable(ctx context.Context) error {
	state := state.GetState(ctx)

	if table, ok := state.GetData(tableKey).(*Table); ok {
		line := state.TrimmedLine

		if tableEndRegex.MatchString(line) {
			table.End(ctx)
			state.Remove(tableKey)
			return state.Consume(ctx)
		}

		if match := tableLineRegex.FindStringSubmatch(line); match != nil {
			table.Add(match[pTableLine])
			return state.Consume(ctx)
		}

		return state.Error("Invalid table line")
	}

	if match := tableRegex.FindStringSubmatch(state.TrimmedLine); match != nil {
		state.SetData(tableKey, &Table{
			env: match[pTableEnv],
		})
		return state.Consume(ctx)
	}

	return nil
}

type Table struct {
	env   string
	lines []string
}

func (l *Table) Add(line string) {
	l.lines = append(l.lines, line)
}

func (l *Table) End(ctx context.Context) {
	b := builder.TeX().
		Begin(l.env).NL()

	for _, line := range l.lines {
		b.Macro(line).NL()
	}

	b.End()

	document.GetDocument(ctx).Write(b)
}
