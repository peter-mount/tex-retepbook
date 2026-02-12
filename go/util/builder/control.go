package builder

func (t *tex) If(b bool, true Handler) Builder {
	return t.IfElse(b, true, nil)
}

func (t *tex) IfElse(b bool, true, false Handler) Builder {
	if b {
		return true.Do(t)
	} else {
		return false.Do(t)
	}
}

func (t *tex) NL() Builder { return t.append("\n") }

func (t *tex) Para() Builder { return t.append("\n\n") }

func (t *tex) NewLine() Builder { return t.append("\\\\\n") }
