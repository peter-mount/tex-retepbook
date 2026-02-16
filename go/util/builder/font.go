package builder

import "github.com/peter-mount/retep/go/util"

func (t *tex) BFSeries() Builder {
	return t.append(util.BFSeries)
}

func (t *tex) Color(c string) Builder {
	return t.append(util.Color, `{`, c, `}`)
}

func (t *tex) Emph() Builder {
	return t.append(util.Emph).Brace()
}

func (t *tex) ItShape() Builder {
	return t.append(util.ItShape)
}

func (t *tex) TextBF() Builder {
	return t.append(util.TextBF).Brace()
}

func (t *tex) TextIT() Builder {
	return t.append(util.TextIT).Brace()
}

func (t *tex) TextTT() Builder {
	return t.append(util.TextTT).Brace()
}

func (t *tex) NormalFont() Builder {
	return t.append(util.NormalFont)
}
