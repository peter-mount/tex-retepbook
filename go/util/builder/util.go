package builder

func (t *tex) Space() Builder {
	return t.Macro(`\ `)
}

func (t *tex) NBSpace() Builder {
	return t.Macro(`~`)
}

func (t *tex) XSpace() Builder {
	return t.Macro(`\xspace`)
}

func (t *tex) TextSection() Builder {
	return t.Macro(`\textsection`)
}

func (t *tex) VRef(label string) Builder {
	return t.TextSection().Space().Macro(`\vref`).Brace().Append(label).End()
}
