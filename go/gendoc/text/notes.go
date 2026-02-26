package text

import (
	"context"
	"github.com/peter-mount/retep/go/gendoc/document"
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
)

const (
	notePrefix   = "%%NOTE "
	postItPrefix = "%%POSTIT "
)

var (
	pNoteType   int
	pNoteConfig int
	pNoteText   int
	noteRegex   = regex.New().
		//
		StartOfLine().
		// Note command
		OneOf(&pNoteType, notePrefix, postItPrefix).
		// Note config
		WhiteSpace().
		OptionalGroup(nil).
		Append(`\{`).
		Group(&pNoteConfig).Append(`[^}]*`).End().
		Append(`\}`).
		End().
		// Note text
		WhiteSpace().
		Group(&pNoteText).Append(`.+`).End().
		WhiteSpace().
		EndOfLine().
		MustCompile()
)

func notes(ctx context.Context) error {
	state := state2.GetState(ctx)

	match := noteRegex.FindStringSubmatch(state.TrimmedLine)
	if match == nil {
		return nil
	}

	noteType, config, text := match[pNoteType], match[pNoteConfig], match[pNoteText]

	b := builder.TeX()

	switch noteType {
	case notePrefix:
		if config == "" {
			config = "r"
		}
		b.Begin(util.WrapStuff).
			Square().Macro(config).End().NL().
			Append(text).
			End().
			NL()

	case postItPrefix:
		b.Macro(`\postit`)
		if config != "" {
			b.Square().Macro(config).End()
		}
		b.Brace().AppendPlain(text).End().
			NL()

	}

	document.GetDocument(ctx).Write(b)

	return task.StopTask
}
