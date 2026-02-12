package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util/builder"
	"strings"
)

const (
	environmentReferencePrefix = "%%REFENVIRONMENT "
)

func environmentReference(ctx context.Context) error {

	trimmed := state.GetState(ctx).
		TrimmedLine[len(environmentReferencePrefix):]

	s := strings.SplitN(trimmed, " ", 2)

	// Environments should be named without the leading \
	macro := strings.TrimPrefix(strings.TrimSpace(s[0]), `\\`)

	reference := ""
	if len(s) > 1 {
		reference = strings.ToLower(s[1])
	}
	if macro != "" {
		document.GetDocument(ctx).
			Writeln(builder.TeX().EnvironmentIndex(macro, reference).Build())
	}

	return nil
}
