package builder

func (t *tex) Begin(env string) Builder {
	return t.append(`\begin{`, env, `}`).
		begin(func() {
			t.append(`\end{`, env, `}`)
		})
}
