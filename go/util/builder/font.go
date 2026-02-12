package builder

func (t *tex) Color(c string) Builder {
	return t.append(`\color{`, c, `}`)
}

func (t *tex) Emph() Builder {
	return t.append(`\emph`).Brace()
}

func (t *tex) ItShape() Builder {
	return t.append(`\itshape`)
}

func (t *tex) TextBF() Builder {
	return t.append(`\textbf`).Brace()
}

func (t *tex) TextIT() Builder {
	return t.append(`\textit`).Brace()
}

func (t *tex) TextTT() Builder {
	return t.append(`\texttt`).Brace()
}
