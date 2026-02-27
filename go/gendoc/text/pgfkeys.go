package text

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

const (
	pgfKeysDefKey    = `programCommand` // color for keys
	pgfKeysDefOption = `programOption`  // color for options
	pgfKeysDefLink   = `programCommand` // color for links to other keys
)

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

	// We will extend this
	comment := builder.TeX().
		NL().
		PgfKeys().
		PgfKeyBlock(`/retep/synopsis`).NL().
		// Full key name
		PgfKeySet(`name`).
		Brace()

	// indexGroup in normal font if present
	if indexGroup != "" {
		comment.Append(indexGroup).Append(`/`)
	}

	comment.
		// the key name highlighted
		Brace().Color(pgfKeysDefKey).Append(indexTitle).End().
		// End the name key
		End().
		PgfKeyEnd()

	// Description
	if commentValue != "" {
		comment.
			PgfKeySet(`description`).
			Brace().Append(commentValue).End().
			PgfKeyEnd()
	}

	b := builder.TeX()

	// When false then the section, synopsis etc are not included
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

	case "code":
		syntax(comment, indexTitle, "arg")

	case "code 2 args":
		syntax(comment, indexTitle, "arg1", "arg2")

	case "code n args":
		syntax(comment, indexTitle, "numArg", "arg1", "...", "arg n")

	case "default":
		comment.
			PgfKeySet("description").Brace().
			Append("Set the default value of the key, used if the keys ").
			Emph().Append(".code").End().
			Append(" is called with no argument.").
			End().PgfKeyEnd()

	case "forward to":
		comment.
			PgfKeySet("item").
			Brace().Append("Forwards to").End().
			Brace().
			TextTT().Color(pgfKeysDefLink).Append(getKeyPath(arg, ctx)).End().
			Space().
			// Vref in mbox so it splits
			MBox().
			Append("defined at ").VRef(util.LabelKey("key", arg)).
			End().
			//
			End().PgfKeyEnd()

	case "initial":
		comment.
			PgfKeySet("description").Brace().
			Append("Set the initial value of the key.").
			End().PgfKeyEnd()

	case "is choice":

	case "is if":
		comment.
			PgfKeySet("note").Brace().
			Append("This utilises the ").
			TextTT().Append(`\if`).Append(arg).End().
			Space().
			Append("macro.").
			End().PgfKeyEnd().
			//
			PgfKeySet("blank line").Brace().
			Append("You can use the following to handle it's state:").
			End().PgfKeyEnd().
			//
			PgfKeySet("example").Brace().
			Append(`\if`).Append(arg).Append(`{true code} \fi`).
			End().PgfKeyEnd().
			//
			PgfKeySet("example").Brace().
			Append(`\if`).Append(arg).Append(`{true code} \else {false code} \fi`).
			End().PgfKeyEnd()

	case "list":
		comment.
			PgfKeySet("description").Brace().
			Append("Defines a comma separated list of options. When invoked, the .code handler will be passed each one of these values.").
			End().PgfKeyEnd()

		if arg != "" {
			comment.
				PgfKeySet("note").Brace().
				Append("The list is setup with the values: ").
				Append(arg).
				End().PgfKeyEnd()
		}

	case "store in", "estore in":
		comment.
			PgfKeySet("note").Brace().
			Append("This stores the value into the macro ").
			Append(arg).
			Append(".")
		if handlerName[0] == 'e' {
			comment.Append(" The value stored will be expanded first.")
		}
		comment.
			End().PgfKeyEnd()

	case "style":
		comment.
			PgfKeySet("description").Brace().
			Append("This defines a style which can be reused.").
			End().PgfKeyEnd()

	case "value forbidden":
		comment.
			PgfKeySet("description").Brace().
			Append("This marks that the key cannot have a value set to it.").
			End().PgfKeyEnd()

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
			Macro(comment.Build()).NL().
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

func syntax(b builder.Builder, name string, args ...string) builder.Builder {
	var opts []string

	b.PgfKeySet("syntax").Brace().
		//
		Brace().Color(pgfKeysDefKey).Append(name).End().
		Append(`=`)

	for _, arg := range args {
		switch arg {
		case "...", `\dots`:
			b.Dots()

		default:
			b.Append(`{`).Brace().Color(pgfKeysDefOption).Append(arg).End().Append(`\}`)
			opts = append(opts, arg)
		}
	}
	b.
		End().
		PgfKeyEnd()

	if len(opts) > 0 {
		b.PgfKeySet("heading").
			Brace().Append("Options").End().
			PgfKeyEnd()

		for _, opt := range opts {
			desc, exists := options[opt]
			if !exists {
				desc = opt
			}
			b.PgfKeySet("item").
				Brace().Color(pgfKeysDefOption).Append(opt).End().
				Brace().Append(desc).End().
				PgfKeyEnd()
		}
	}

	return b
}

var (
	options = map[string]string{
		"arg":    "Argument",
		"arg1":   "Argument \\textit{1}",
		"arg2":   "Argument \\textit{2}",
		"numArg": "Number of arguments",
		"arg n":  "Argument \\textit{n}",
	}
)
