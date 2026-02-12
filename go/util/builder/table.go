package builder

func (t *tex) Table(caption, label string) Builder {
	return t.Begin("table").Macro(`[ht]`).
		Caption(caption).
		Label(label)
}

func (t *tex) Tablular(colDef string) Builder {
	return t.Begin("tablular").Macro(`{` + colDef + `}`)
}

func (t *tex) TablularStar(width, colDef string) Builder {
	return t.Begin("tablular*").Macro(`{` + width + `}`).Macro(`{` + colDef + `}`)
}

func (t *tex) TopRule() Builder {
	return t.append(`\toprule`)
}

func (t *tex) MidRule() Builder {
	return t.append(`\midrule`)
}

func (t *tex) BottomRule() Builder {
	return t.append(`\bottomrule`)
}

func (t *tex) TabCellBreak() Builder {
	return t.append(` & `)
}

func (t *tex) TabRowEnd() Builder {
	return t.append(` \\ `)
}
