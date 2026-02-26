package text

import (
	"context"
	"github.com/peter-mount/retep/go/gendoc/document"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"strings"
)

const (
	tableKey = "tableKey"
)

var (
	pTableEnv     int
	pTableLabel   int
	pTableCaption int
	tableRegex    = regex.New().
		//
		StartOfLine().WhiteSpace().OneOf(nil, `%%%`, `%%`).WhiteSpace().
		OneOf(&pTableEnv, `TABLE`, `FIGURE`, `ITEMIZE`, `LINES`).
		OptionalGroup(nil).
		WhiteSpace().
		Group(&pTableLabel).Append(`[a-zA-Z0-9@:]+`).End().
		WhiteSpace().
		Group(&pTableCaption).Append(`.+`).End().
		WhiteSpace().
		End().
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

	pLabelLineLabel int
	pLabelLineLine  int
	labelLineRegex  = regex.New().
		//
		StartOfLine().
		WhiteSpace().
		Group(&pLabelLineLabel).Append(`[a-zA-Z0-9@:]+`).End().
		WhiteSpace().
		Group(&pLabelLineLine).Append(`.+`).End().
		EndOfLine().
		MustCompile()
)

// environments handles environments like table, figure or itemize, where we want to restrict the parser
// to a specific set of contents which ends on the %%END line.
func environments(ctx context.Context) error {
	state := state.GetState(ctx)

	if table, ok := state.GetData(tableKey).(*Table); ok {
		line := state.TrimmedLine

		if tableEndRegex.MatchString(line) {
			err := table.End(ctx)
			if err == nil {
				state.Remove(tableKey)
				err = state.Consume(ctx)
			}
			return err
		}

		if match := tableLineRegex.FindStringSubmatch(line); match != nil {
			if err := table.Add(ctx, match[pTableLine]); err != nil {
				return err
			}
			return state.Consume(ctx)
		}

		return state.Error("Invalid table line")
	}

	if match := tableRegex.FindStringSubmatch(state.TrimmedLine); match != nil {
		state.SetData(tableKey, &Table{
			env:     strings.ToLower(match[pTableEnv]),
			caption: match[pTableCaption],
			label:   match[pTableLabel],
		})
		return state.Consume(ctx)
	}

	return nil
}

type Table struct {
	env     string
	caption string
	label   string
	lines   []string
}

func (l *Table) Add(ctx context.Context, line string) error {
	switch l.env {
	case "lines":
		match := labelLineRegex.FindStringSubmatch(line)
		if match == nil {
			return state.GetState(ctx).Errorf("Invalid LINES line")
		}

		label := match[pLabelLineLabel]
		if prefix := state.GetState(ctx).Get(util.MacroLabelKey); prefix != "" {
			label = prefix + ":" + label
		}

		l.lines = append(l.lines, builder.TeX().
			HFill().
			TextTT().
			Macro(util.Ref).Brace().Append(label).End().
			End().
			TabCellBreak().
			Append(match[pLabelLineLine]).
			TabRowEnd().
			Build())

	default:
		l.lines = append(l.lines, line)
	}

	return nil
}

func (l *Table) End(ctx context.Context) error {
	state := state.GetState(ctx)

	b := builder.TeX()
	switch l.env {
	case util.Table:
		b.
			Table(
				builder.FloatPos().
					Here().
					Top(),
				l.caption,
				l.label).
			NL().
			Using(l.Lines).
			End()

	case util.Figure:
		b.
			Figure(
				builder.FloatPos().
					Here().
					Top(),
				l.caption,
				l.label).
			NL().
			Using(l.Lines).
			End()

	case util.Itemize:
		if len(l.lines) == 0 {
			return state.Errorf("No items in ITEMIZE? Will cause warnings in LaTeX")
		}
		b.Begin(l.env).
			NL().
			Using(l.Lines).
			End()

	case "lines":
		b.
			Table(
				builder.FloatPos().
					Here().
					Top(),
				l.caption,
				l.label).
			Tabular(builder.TabularPosDefault,
				builder.ColDef().
					P("1cm").
					P("10cm")).
			NL().
			TopRule().NL().
			HFill().SoftSpace().Append(`Line`).TabCellBreak().
			Append(`Description`).TabRowEnd().MidRule().NL().
			Using(l.Lines).
			BottomRule().
			End(). // tabular
			End(). // table
			NL()

	default:
		return state.Errorf("Unknown environment %q", l.env)
	}

	document.GetDocument(ctx).Write(ctx, b)

	return nil
}

func (l *Table) Lines(b builder.Builder) builder.Builder {
	for _, line := range l.lines {
		b.Macro(line).NL()
	}
	return b
}
