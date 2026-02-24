package dataset

import (
	"github.com/peter-mount/retep/go/util"
)

// task returns true if the task should stop and the row r2 should not be appended to the group.
type task func(g DataGroup, r DataRow) bool

func (a task) Then(b task) task {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	return func(g DataGroup, r DataRow) bool {
		return a(g, r) || b(g, r)
	}
}

// Do will run the task if it isn't nil.
func (a task) Do(g DataGroup, r DataRow) bool {
	if a == nil {
		return false
	}
	return a(g, r)
}

func (b *builder) Blank(col string) Builder {
	blankId := b.header(col)
	b.task = b.task.Then(func(g DataGroup, r DataRow) bool {
		if r.Contains(blankId) {
			// Find the last non-blank column
			var last DataRow
			for i := g.Size() - 1; i > -1; i-- {
				if r1 := g.Get(i); r1.Get(blankId) != "" {
					last = r1
					break
				}
			}

			// Found and it matches this row then blank it
			if last != nil && last.Get(blankId) == r.Get(blankId) {
				r[blankId] = ""
			}
		}

		// Always return false as we are not discarding r here
		return false
	})
	return b
}

func (b *builder) ExcludeDuplicate(col string, cols ...string) Builder {
	colIds := b.headerIds(col, cols)
	b.task = b.task.Then(func(g DataGroup, r DataRow) bool {
		last := g.GetLast()
		if last == nil {
			return false
		}

		for _, colId := range colIds {
			if s := last.Get(colId); s == "" || s != r.Get(colId) {
				// Fail on first non-match
				return false
			}
		}

		// All match at this point
		return true
	})
	return b
}
func (b *builder) Merge(col, with, sep string) Builder {
	group := b.header(col)
	merge := b.header(with)
	b.task = b.task.Then(func(g DataGroup, r DataRow) bool {
		last := g.GetLast()
		if last == nil {
			return false
		}

		as, bs := last.Get(group), r.Get(group)
		ret := as == bs && last.Contains(merge)

		if ret {
			last[merge] = util.Join(sep, last.Get(merge), r.Get(merge))
		}

		return ret
	})
	return b
}
