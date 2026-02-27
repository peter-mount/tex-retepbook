package text

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/gendoc/document"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
)

const (
	labelKey    = "LABEL"
	vRefKey     = "VREF"
	vPageRefKey = "VPAGEREF"
)

var (
	pLabelType int
	pLabelKey  int
	labelRegex = regex.New().
		//
		StartOfLine().
		Append(`%%`).
		OneOf(&pLabelType, labelKey, vPageRefKey, vRefKey).
		Append(` `).
		WhiteSpace().
		Group(&pLabelKey).Append(`[a-zA-Z0-9:@]+`).End().
		MustCompile()
)

func label(ctx context.Context) error {
	state := state2.GetState(ctx)
	match := labelRegex.FindStringSubmatch(state.TrimmedLine)
	if match == nil {
		return nil
	}

	labelType, labelKeyVal := match[pLabelType], match[pLabelKey]

	b := builder.TeX()
	switch labelType {
	case labelKey:
		b.Label(labelKeyVal)

	case vRefKey:
		b.VRef(labelKeyVal)

	case vPageRefKey:
		b.VPageRef(labelKeyVal)

	default:
		return fmt.Errorf("unknown label command %q %q", labelType, labelKeyVal)
	}

	document.GetDocument(ctx).
		Write(ctx, b)

	return task.StopTask
}
