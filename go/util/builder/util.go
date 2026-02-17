package builder

import "github.com/peter-mount/retep/go/util"

func (t *tex) Space() Builder {
	return t.append(`\ `)
}

func (t *tex) SoftSpace() Builder {
	return t.append(` `)
}

func (t *tex) NBSpace() Builder {
	return t.Macro(`~`)
}

func (t *tex) XSpace() Builder {
	return t.Macro(util.XSpace)
}

func (t *tex) VisibleSpace() Builder {
	return t.Macro(util.TextVisibleSpace)
}

func (t *tex) Dots() Builder {
	return t.Macro(util.Dots)
}

func (t *tex) MBox() Builder {
	return t.Macro(util.MBox).Brace()
}

func (t *tex) HFill() Builder {
	return t.Macro(`\hfill`)
}

func (t *tex) Def() Builder {
	return t.Macro(`\def`)
}

func (t *tex) TextSection() Builder {
	return t.Macro(`\textsection`)
}

func (t *tex) VPageRef(label string) Builder {
	return t.SoftSpace().
		Macro(`\vpageref`).
		Brace().Append(util.LabelKey("", label)).End()
}

func (t *tex) VPageRef2(thisPage, label string) Builder {
	return t.SoftSpace().
		Macro(`\vpageref`).
		Square().Append(thisPage).End().
		Brace().Append(util.LabelKey("", label)).End()
}

func (t *tex) VRef(label string) Builder {
	return t.TextSection().Space().
		Macro(`\vref`).
		Brace().Append(util.LabelKey("", label)).End()
}

func (t *tex) VRefSide(name, label string) Builder {
	return t.Macro(`\vrefSide`).
		Brace().Append(name).End().
		Brace().Append(util.LabelKey("", label)).End()
}

func (t *tex) VRefSideS(name, label string) Builder {
	return t.Macro(`\vrefSideS`).
		Brace().Append(name).End().
		Brace().Append(util.LabelKey("", label)).End()
}

func (t *tex) VRefSideQ(name, label string) Builder {
	return t.Macro(`\vrefSideQ`).
		Brace().Append(name).End().
		Brace().Append(util.LabelKey("", label)).End()
}

func (t *tex) VRefSidePlain(name, label string) Builder {
	return t.Macro(`\vrefSidePlain`).
		Brace().Append(name).End().
		Brace().Append(util.LabelKey("", label)).End()
}

func (t *tex) VRefSideSection(name, label string) Builder {
	return t.Macro(`\vrefSideSection`).
		Brace().Append(name).End().
		Brace().Append(util.LabelKey("", label)).End()
}

func (t *tex) VRefMargin(name, label string) Builder {
	return t.Macro(`\vrefSideSection`).
		Brace().Append(name).End().
		Brace().Append(util.LabelKey("", label)).End()
}
