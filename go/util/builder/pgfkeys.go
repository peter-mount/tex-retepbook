package builder

func (t *tex) PgfKeys() Builder {
	return t.Macro(`\pgfkeys`).Brace()
}

func (t *tex) PgfKeyBlock(name string) Builder {
	return t.PgfKeySet(name).Brace()
}

func (t *tex) PgfKey(name string) Builder {
	return t.Append(name)
}

func (t *tex) PgfKeyEnd() Builder {
	return t.Append(`,`).NL()
}

func (t *tex) PgfKeySet(name string) Builder {
	return t.AppendPlain(name).Append(`=`)
}
