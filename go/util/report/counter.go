package report

import "github.com/peter-mount/retep/go/util"

type CounterType uint8

const (
	CounterNone  CounterType = iota
	CounterTotal CounterType = 1 << (iota - 1)
	CounterCount
)

func (r *report) CounterSection(title, label string, c util.Counter, counterType CounterType) Report {
	var section Section

	total := 0

	first := true
	_ = c.ForEach(func(s string, i int) error {
		if section == nil {
			section = r.Section(title).
				SetHeaders(label, "Count").
				Align(1, AlignRight)
		}

		if first {
			first = false
		} else {
			section.Separator()
		}

		section.AppendN(s, i)
		total += i

		return nil
	})

	if section != nil {
		if counterType != CounterNone {
			section.Separator()
		}

		if (counterType & CounterCount) != 0 {
			section.AppendN("Count", c.Size())
		}

		if (counterType & CounterTotal) != 0 {
			section.AppendN("Total", total)
		}

		section.End()
	}

	return r
}
