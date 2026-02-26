package tex

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/gendoc/document"
	"github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"github.com/peter-mount/retep/go/util/task"
	"path/filepath"
	"strings"
)

var (
	// Used for start of \pgfkeys
	pgfKeyStartComment int // Comment text
	pgfKeyStart        = regex.New().
		//NotInComment(&pgfKeyStartInComment).
		StartOfLine().WhiteSpace().
		Append(`\\pgfkeys{`).
		Comment(&pgfKeyStartComment).
		MustCompile()
)

const (
	pgfKeyPath          = "pgfKeyPath"
	pgfDisabledFlag     = "PGF"
	pgfDisableAfterNext = "PGFNext"
)

var (
	// pgfkeys definition
	pgfKeyDefKeyName         int // key name including the path
	pgfKeyDefHandlerName     int // key handler name
	pgfKeyDefDefinitionValue int // First {} value, e.g. number of args in "code n args"
	pgfKeyDefComment         int // Comment text
	pgfKeyDef                = regex.New().
					StartOfLine().WhiteSpace().
					Group(&pgfKeyDefKeyName).Append(`[a-zA-Z0-9 /]+`).End().
					Append(`/\.`).
					Group(&pgfKeyDefHandlerName).Append(`[a-zA-Z0-9 \t]+`).End().
					WhiteSpace().
					OptionalGroup(nil).Append(`=`).WhiteSpace().
					Group(&pgfKeyDefDefinitionValue).Append(`[^%,]+`).End().
					End(). // end optional
					Append(`,?`).
					Comment(&pgfKeyDefComment).
					MustCompile()
)

func PgfKeys(a task.Task) task.Task {
	return a.
		Then(pgfKeyStartDef).
		Then(pgfKeysDef).
		// Used to start/stop pgf processing.
		Match(
			// Disable all flags, e.g. default mode
			state.Disable(pgfDisabledFlag, pgfDisableAfterNext),
			util.Equals, "%%STARTPGF").
		Match(
			// Disable operations
			state.Enable(pgfDisabledFlag),
			util.Equals, "%%STOPPGF").
		Match(
			// We want the next key but then stop
			task.Of(
				state.Disable(pgfDisabledFlag),
				state.Enable(pgfDisableAfterNext),
			),
			util.Equals, "%%STARTPGFBLOCK")
}

// pgfKeyDisableNext disables processing if after next is true
func pgfKeyDisableNext(ctx context.Context) error {
	state := state.GetState(ctx)
	if state.IsBool(pgfDisableAfterNext) {
		state.SetBool(pgfDisabledFlag, true)
		state.SetBool(pgfDisableAfterNext, false)
	}
	return nil
}

func pgfKeyStartDef(ctx context.Context) error {
	state := state.GetState(ctx)
	if state.IsBool(pgfDisabledFlag) {
		return nil
	}

	trimmed := state.TrimmedLine

	match := pgfKeyStart.FindStringSubmatch(trimmed)
	if match == nil {
		return nil
	}
	comment := match[pgfKeyStartComment]

	// Set to / which pgfkeys actually does
	state.Set(pgfKeyPath, "/")

	if comment != "" {
		document.GetDocument(ctx).
			Write(ctx, builder.TeX().
				NL().
				Comment(comment))
	}

	return nil
}

// pgfKeysDef handles a key definition.
func pgfKeysDef(ctx context.Context) error {
	state := state.GetState(ctx)
	if state.IsBool(pgfDisabledFlag) {
		return nil
	}

	trimmed := state.TrimmedLine

	match := pgfKeyDef.FindStringSubmatch(trimmed)
	if match == nil {
		return nil
	}

	keyName, handlerName := match[pgfKeyDefKeyName], match[pgfKeyDefHandlerName]
	arg, commentValue := match[pgfKeyDefDefinitionValue], match[pgfKeyDefComment]

	// We will extend this
	comment := builder.TeX().
		Append(commentValue).
		NL()

	handlerName = strings.TrimSpace(handlerName)

	doc := document.GetDocument(ctx)

	// Full path to the key
	keyPath := getKeyPath(keyName, ctx)

	// Index group/title
	indexGroup := state.Get(pgfKeyPath)
	indexTitle := keyName
	if strings.HasPrefix(indexTitle, "/") {
		indexGroup = filepath.Dir(indexTitle)
		indexTitle = filepath.Base(indexTitle)
	}
	pubTitle := util.Join("!", indexGroup, indexTitle)

	b := builder.TeX()

	includeSection := true

	switch handlerName {
	case "cd":
		if strings.HasPrefix(keyName, "/") {
			state.Set(pgfKeyPath, keyName)
		}

		includeSection = false
		b.NL().
			Append("Change key path to ").
			TextTT().Append(state.Get(pgfKeyPath)).End().
			NL()

	case "code", "code 2 args", "code n args":

	case "default":
		comment.
			Append("Set the default value of the key, used if the keys ").
			Emph().Append(".code").End().
			Append(" is called with no argument.").
			NL()

	case "forward to":
		comment.
			NL().
			Append("This key forwards to ").
			TextTT().Append(getKeyPath(arg, ctx)).End().
			Space().
			Append("defined at").
			Space().
			VRef(util.LabelKey("key", arg)).
			NL()

	case "initial":
		comment.Append("Set the initial value of the key.")

	case "is choice":

	case "is if":
		comment.
			Para().
			Append("This utilises the ").
			TextTT().Append(`\if`).Append(arg).End().
			Space().
			Append("macro.").
			NL().
			Append("You can use the following to handle it's state:").
			NL().
			BeginListingPlain().
			Append(`
    \if`).Append(arg).Append(`
      % Code to run if the value is true.
    \else
      % Code to run if the value is false
    \fi
`).End()

	case "list":
		comment.
			Append("Defines a comma separated list of options. When invoked, the .code handler will be passed each one of these values.").NL()
		if arg != "" {
			comment.Append("The list is setup with the values: ").Append(arg).NL()
		}

	case "store in", "estore in":
		comment.
			NL().
			Append("This stores the value into the macro ").
			Append(arg).
			Append(".")
		if handlerName[0] == 'e' {
			comment.Append(" The value stored will be expanded first.")
		}

	case "style":
		comment.
			Append("This defines a style which can be reused.").
			NL()

	case "value forbidden":
		comment.
			Append("This marks that the key cannot have a value set to it.")

	// TikZ
	case "pic":

	default:
		fmt.Printf("%s:%d:unknown pgfkeys handler %q:\nkey %q arg%q\ncomment %q\n",
			state.FileName, state.LineNo,
			handlerName,
			keyName, arg,
			comment)
	}

	if includeSection {
		doc.FirstSection(ctx)
		b.MiniSec().Append(keyPath).End().
			Label(util.LabelKey("key", keyPath)).
			Include(comment).
			IndexMacro3("", "retep", pubTitle, "", util.IndexDefinition).
			IndexMacro3("pgfkeys", "retep", pubTitle, "", util.IndexDefinition)
	}

	doc.Write(ctx, b)

	// Fall through to handle disable next
	return pgfKeyDisableNext(ctx)
}

func getKeyPath(key string, ctx context.Context) string {
	if strings.HasPrefix(key, "/") {
		return key
	}

	return filepath.Join(state.GetState(ctx).Get(pgfKeyPath), key)
}
