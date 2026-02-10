package macros

import (
	"context"
	"github.com/peter-mount/retep/go/document"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"strings"
)

const (
	environmentReferencePrefix = "%%REFENVIRONMENT "
)

func environmentReference(ctx context.Context) error {
	state := state2.GetState(ctx)
	trimmed := state.TrimmedLine[len(environmentReferencePrefix):]

	s := strings.SplitN(trimmed, " ", 2)

	// Environments should be named without the leading \
	macro := strings.TrimPrefix(strings.TrimSpace(s[0]), `\\`)

	reference := ""
	if len(s) > 1 {
		reference = strings.ToLower(s[1])
	}

	doc := document.GetDocument(ctx)

	if macro != "" {
		idx := util.EnvironmentIndex(macro, reference)
		if idx != "" {
			doc.Writeln(idx)
		}
	}

	return nil
}
