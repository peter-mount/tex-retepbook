package report

type group struct {
	child
}

func (r *report) Group(title string) Report {
	g := &group{
		child{
			Report: r,
			Title:  title,
		},
	}
	r.addChild(g)
	return r
}

func (g *group) Class() string {
	return "group"
}
