package dataset

import (
	"github.com/peter-mount/retep/go/util"
)

// task returns true if the task should stop and the row r2 should not be appended to the group.
type task func(r DataRow) bool

func (a task) Then(b task) task {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	return func(r DataRow) bool {
		return a(r) || b(r)
	}
}

// Do will run the task if it isn't nil.
func (a task) Do(r DataRow) bool {
	if a == nil {
		return false
	}
	return a(r)
}

func (b *builder[A]) GroupBy(col string, cols ...string) Builder[A] {
	colIds := b.headerIds(col, cols)
	b.groupBy = b.groupBy.Then(func(r DataRow) bool {
		if !colsMatch(colIds, b.group.GetLast(), r) {
			b.addDataGroup()
		}
		// Always return false
		return false
	})
	return b
}

func (b *builder[A]) Blank(col string) Builder[A] {
	blankId := b.header(col)
	b.blank = b.blank.Then(func(r DataRow) bool {
		if r.Contains(blankId) {
			// Find the last non-blank column
			var last DataRow
			for i := b.group.Size() - 1; i > -1; i-- {
				if r1 := b.group.Get(i); r1.Get(blankId) != "" {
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

func (b *builder[A]) runBlank() {
	if b.blank == nil {
		return
	}

	// Run through each group and reform passing any blanking on it
	for gi, g := range b.table {
		b.group = nil
		for _, r := range g {
			b.blank.Do(r)
			b.group = append(b.group, r)
		}
		b.table[gi] = b.group
	}
}

func (b *builder[A]) ExcludeDuplicate(col string, cols ...string) Builder[A] {
	colIds := b.headerIds(col, cols)
	b.groupBy = b.groupBy.Then(func(r DataRow) bool {
		return colsMatch(colIds, b.group.GetLast(), r)
	})
	return b
}

func colsMatch(colIds []int, r1, r2 DataRow) bool {
	if r1 == nil || r2 == nil {
		return false
	}

	for _, colId := range colIds {
		if s := r1.Get(colId); s != r2.Get(colId) {
			return false
		}
		//if s := r1.Get(colId); s == "" || s != r2.Get(colId) {
		//	return false
		//}
	}

	// All match at this point
	return true
}

func (b *builder[A]) Merge(with, sep, col string, cols ...string) Builder[A] {
	group := b.headerIds(col, cols)
	merge := b.header(with)
	b.groupBy = b.groupBy.Then(func(r DataRow) bool {
		last := b.group.GetLast()
		if last == nil {
			return false
		}

		ret := colsMatch(group, last, r) && last.Contains(merge)

		if ret {
			last[merge] = util.JoinNonBlank(sep, last.Get(merge), r.Get(merge))
		}

		return ret
	})
	return b
}
