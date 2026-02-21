package report

import "github.com/peter-mount/retep/go/util"

func (r *report) CounterSection(title, label string, c util.Counter, counterType CounterType) Report {
	var section ReportSection

	total := 0

	first := true
	_ = c.ForEach(func(s string, i int) error {
		if section == nil {
			section = r.Section(title).
				Headers(label, "Count").
				SetLeft(0)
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
