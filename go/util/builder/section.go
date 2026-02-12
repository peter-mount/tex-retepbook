package builder

func (t *tex) Minisec() Builder {
	return t.append(`\minisec`).Brace()
}
