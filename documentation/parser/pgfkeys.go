package parser

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// Used for start of \pgfkeys
	pgfKeyStart = regexp.MustCompile(`^\\pgfkeys{` + CommentPattern)

	// pgfkeys definition
	//	0	Entire statement matched
	//	1	key name
	//	2	key handler name
	//	3	definition start
	//	4	definition start
	//  5	Any comment
	//	6	Comment text minus % prefix
	pgfKeyDef = regexp.MustCompile(
		// Key name
		`([a-zA-Z /]+)/\.([a-zA-Z0-9 \t]+)` +
			WhiteSpacePattern +
			// config definition
			`(=` + WhiteSpacePattern + `([^%,]+))?` +
			// , separator at end of line
			`,?` +
			CommentPattern)
)

func PgfKeysPhase1(a Task) Task {
	return a.Then(func(ctx context.Context) error {
		RegisterRegexImpl(&RegexMacro{Regex: pgfKeyStart, Impl: pgfKeyStartDef})
		RegisterRegexImpl(&RegexMacro{Regex: pgfKeyDef, Impl: pgfKeysDef})
		return nil
	})
}

func pgfKeyStartDef(ctx context.Context, s []string) string {
	comment := s[2]

	// Set to / which pgfkeys actually does
	GetState(ctx).KeyPath = "/"

	if comment != "" {
		GetDocument(ctx).Writef("\n%s\n", comment)
	}

	return ""
}

// Whilst formatting the index, if the line being matched has a comment, e.g. Non-whitespace characters after the %
// then strip it out of the source and use it as a minisec section
func pgfKeysDef(ctx context.Context, s []string) string {
	keyName, handlerName, arg, comment := s[1], s[2], s[4], s[6]

	handlerName = strings.TrimSpace(handlerName)

	state := GetState(ctx)
	doc := GetDocument(ctx)

	// Full path to the ket
	keyPath := getKeyPath(keyName, ctx)

	// Index group/title
	indexGroup := state.KeyPath
	indexTitle := keyName
	if strings.HasPrefix(indexTitle, "/") {
		indexGroup = filepath.Dir(indexTitle)
		indexTitle = filepath.Base(indexTitle)
	}
	pubTitle := Join("!", indexGroup, indexTitle)

	switch handlerName {
	case "cd":
		if strings.HasPrefix(keyName, "/") {
			state.KeyPath = keyName
		}
		//doc.Section("subsection", getKeyPath(keyName, ctx))
		doc.Writef("\nChange key path to \\texttt{%s}\n", state.KeyPath)
		return ""

	case "code", "code 2 args", "code n args":

	case "forward to":
		comment += fmt.Sprintf(
			"\nThis key forwards to \\texttt{%s} defined at %s\n",
			getKeyPath(arg, ctx),
			VRef(LabelKey("key", arg)),
		)

	case "is if":
		comment += fmt.Sprintf(
			`
This utilises the if \texttt{\textbackslash{}if%s}.
You can use the following to handle it's state:
\begin{reteplstplain}
    \if%s
      %% Code to run if the value is true.
    \else
      %% Code to run if the value is false
    \fi
\end{reteplstplain}
`,
			arg,
			arg)

	case "store in", "estore in":
		comment += fmt.Sprintf(
			"\nThis stores the value into the macro %s.",
			EscapeBackslash(arg))
		if handlerName[0] == 'e' {
			comment += " The value stored will be expanded first."
		}

	case "style":
		comment = "This defines a style which can be reused.\n" + comment

	default:
		fmt.Printf("pgfkeys %q\n  %q %q\n  %q\n", keyName, handlerName, arg, comment)
	}

	doc.Minisec(keyPath, comment)
	doc.Writef(`\label{%s}`, LabelKey("key", keyPath))

	return IndexMacro3("", "retep", pubTitle, "", IndexDefinition) +
		IndexMacro3("pgfkeys", "retep", pubTitle, "", IndexDefinition)
}

func getKeyPath(key string, ctx context.Context) string {
	if strings.HasPrefix(key, "/") {
		return key
	}

	return filepath.Join(GetState(ctx).KeyPath, key)
}
