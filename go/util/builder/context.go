package builder

import "context"

const (
	builderContextKey = "builder.Builder"
)

func (t *tex) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, builderContextKey, t)
}

func GetBuilder(ctx context.Context) Builder {
	return ctx.Value(builderContextKey).(Builder)
}
