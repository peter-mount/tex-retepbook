package builder

func (t *tex) BeginListing() Listing {
	return t.beginListing("reteplst")
}

func (t *tex) BeginListingPlain() Listing {
	return t.beginListing("reteplstplain")
}

type Listing interface {
	Append(string) Listing
	End() Builder
}

type listing struct {
	b Builder
}

func (t *tex) beginListing(env string) Listing {
	t.Begin(env)
	return &listing{b: t}
}

func (l *listing) Append(s string) Listing {
	l.b.Macro(s)
	return l
}

func (l *listing) End() Builder {
	return l.b.End()
}
