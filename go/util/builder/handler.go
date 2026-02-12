package builder

type Handler func(Builder) Builder

func (a Handler) Then(b Handler) Handler {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	return func(builder Builder) Builder {
		return b(a(builder))
	}
}

// After will run a after b
func (a Handler) After(b Handler) Handler {
	return b.Then(a)
}

func (a Handler) Do(builder Builder) Builder {
	if a != nil {
		return a(builder)
	}
	return builder
}

func Of(h ...Handler) Handler {
	switch len(h) {
	case 0:
		return nil
	case 1:
		return h[0]
	default:
		var a Handler
		for _, b := range h {
			a = a.Then(b)
		}
		return a
	}
}
