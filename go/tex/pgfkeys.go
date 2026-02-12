package tex

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/document"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// Used for start of \pgfkeys
	pgfKeyStart = regexp.MustCompile(`^\\pgfkeys{` + util.CommentPattern)
)

const (
	pgfKeyStartAll          = iota
	pgfKeyStartCommentOuter //
	pgfKeyStartComment      // Comment text
)

var (
	// pgfkeys definition
	//	0	Entire statement matched
	//	1	key name
	//	2	key handler name
	//	3	definition start
	//	4	definition start
	//  5	Any comment
	//	6	Comment text minus % prefix
	pgfKeyDef = regexp.MustCompile(
		// pgfKeyDefKeyName / pgfKeyDefHandlerName
		`([a-zA-Z0-9 /]+)/\.([a-zA-Z0-9 \t]+)` +
			util.WhiteSpacePattern +
			// pgfKeyDefDefinition & pgfKeyDefDefinitionValue
			`(=` + util.WhiteSpacePattern + `([^%,]+))?` +
			// , separator at end of line
			`,?` +
			util.CommentPattern)
)

const (
	pgfKeyDefAll             = iota
	pgfKeyDefKeyName         // key name including the path
	pgfKeyDefHandlerName     // key handler name
	pgfKeyDefDefinition      //
	pgfKeyDefDefinitionValue // First {} value, e.g. number of args in "code n args"
	pgfKeyDefCommentOuter    //
	pgfKeyDefComment         // Comment text
)

func PgfKeys(a util.Task) util.Task {
	return a.
		Then(pgfKeyStartDef).
		Then(pgfKeysDef)
}

func pgfKeyStartDef(ctx context.Context) error {
	state := state.GetState(ctx)
	trimmed := state.TrimmedLine

	match := pgfKeyStart.FindStringSubmatch(trimmed)
	if match == nil {
		return nil
	}

	comment := match[pgfKeyStartComment]

	// Set to / which pgfkeys actually does
	state.KeyPath = "/"

	if comment != "" {
		document.GetDocument(ctx).
			Writef("%s",
				builder.TeX().
					NL().
					Comment(comment).
					Build())
	}

	return nil
}

// Whilst formatting the index, if the line being matched has a comment, e.g. Non-whitespace characters after the %
// then strip it out of the source and use it as a minisec section
func pgfKeysDef(ctx context.Context) error {
	state := state.GetState(ctx)
	trimmed := state.TrimmedLine

	match := pgfKeyDef.FindStringSubmatch(trimmed)
	if match == nil {
		return nil
	}

	keyName, handlerName := match[pgfKeyDefKeyName], match[pgfKeyDefHandlerName]
	arg, commentValue := match[pgfKeyDefDefinitionValue], match[pgfKeyDefComment]

	// We will extend this
	comment := builder.Of(func(b builder.Builder) builder.Builder {
		return b.Append(commentValue).NL()
	})

	handlerName = strings.TrimSpace(handlerName)

	doc := document.GetDocument(ctx)

	// Full path to the key
	keyPath := getKeyPath(keyName, ctx)

	// Index group/title
	indexGroup := state.KeyPath
	indexTitle := keyName
	if strings.HasPrefix(indexTitle, "/") {
		indexGroup = filepath.Dir(indexTitle)
		indexTitle = filepath.Base(indexTitle)
	}
	pubTitle := util.Join("!", indexGroup, indexTitle)

	includeSection := true
	b := builder.TeX()

	switch handlerName {
	case "cd":
		if strings.HasPrefix(keyName, "/") {
			state.KeyPath = keyName
		}

		includeSection = false
		b.NL().
			Append("Change key path to ").
			TextTT().Append(state.KeyPath).End().
			NL()

	case "code", "code 2 args", "code n args":

	case "default":
		comment.Then(func(b builder.Builder) builder.Builder {
			return b.Append("Set the default value of the key, used if the keys ").
				Emph().Append(".code").End().
				Append(" is called with no argument.").
				NL()
		})

	case "forward to":
		comment.Then(func(b builder.Builder) builder.Builder {
			return b.NL().
				Append("This key forwards to ").
				TextTT().Append(getKeyPath(arg, ctx)).End().
				Space().
				Append("defined at").
				Space().
				VRef(util.LabelKey("key", arg)).
				NL()
		})

	case "initial":
		comment.Then(func(b builder.Builder) builder.Builder {
			return b.Append("Set the initial value of the key.")
		})

	case "is choice":

	case "is if":
		comment.Then(func(b builder.Builder) builder.Builder {
			return b.
				Append("This utilises the if ").
				TextTT().Append(`\if`).Append(arg).End().
				Space().
				Append("macro.").
				NL().
				Append("You can use the following to handle it's state:").
				NL().
				BeginListingPlain().
				Append(`
    \if%s
      %% Code to run if the value is true.
    \else
      %% Code to run if the value is false
    \fi
`).End()
		})

	case "store in", "estore in":
		comment.Then(func(b builder.Builder) builder.Builder {
			b.
				NL().
				Append("This stores the value into the macro ").
				Append(arg).
				Append(".")
			if handlerName[0] == 'e' {
				b.Append(" The value stored will be expanded first.")
			}
			return b
		})

	case "style":
		comment.After(func(b builder.Builder) builder.Builder {
			return b.Append("This defines a style which can be reused.").
				NL()
		})

	case "value forbidden":
		comment.Then(func(b builder.Builder) builder.Builder {
			return b.Append("This marks that the key cannot have a value set to it.")
		})

	// TikZ
	case "pic":

	default:
		fmt.Printf("pgfkeys %q\n  %q %q\n  %q\n", keyName, handlerName, arg, comment)
	}

	if includeSection {
		doc.FirstSection()
		b.Minisec().Append(keyPath).End().
			Label(util.LabelKey("key", keyPath)).
			Using(comment).
			IndexMacro3("", "retep", pubTitle, "", util.IndexDefinition).
			IndexMacro3("pgfkeys", "retep", pubTitle, "", util.IndexDefinition)
	}

	doc.Writef("%s", b.Build())

	return nil
}

func getKeyPath(key string, ctx context.Context) string {
	if strings.HasPrefix(key, "/") {
		return key
	}

	return filepath.Join(state.GetState(ctx).KeyPath, key)
}
