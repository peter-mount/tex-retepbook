package builder

import "github.com/peter-mount/retep/go/util"

func (t *tex) Begin(env string) Builder {
	return t.append(`\begin{`, env, `}`).
		begin(func() {
			t.append(`\end{`, env, `}`)
		})
}

func (t *tex) WidePar() Builder {
	return t.Begin(util.WidePar)
}

func (t *tex) FullWidthPar() Builder {
	return t.Begin(util.FullWidthPar)
}
