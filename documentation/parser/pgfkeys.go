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
	pgfKeyDef = regexp.MustCompile(`([a-zA-Z /]+)/\.([a-zA-Z0-9 ]+)(=(.*))?` + CommentPattern)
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
	keyName, handlerName, comment := s[1], s[2], s[6]
	fmt.Printf("pgfkeys %q %q %q\n", keyName, handlerName, comment)

	state := GetState(ctx)
	doc := GetDocument(ctx)

	// .cd we just store the path if it's absolute
	if handlerName == "cd" {
		if strings.HasPrefix(keyName, "/") {
			state.KeyPath = keyName
		}
		doc.Writef("\nChange key path to \\texttt{%s}", state.KeyPath)
		return ""
	}

	indexGroup := state.KeyPath
	indexTitle := keyName

	if strings.HasPrefix(indexTitle, "/") {
		indexGroup = filepath.Dir(indexTitle)
		indexTitle = filepath.Base(indexTitle)
	}

	pubTitle := Join("!", indexGroup, indexTitle)

	// title in the pgfkeys index,
	//auxTitle := strings.TrimPrefix(indexTitle, "/retep")

	doc.Minisec(filepath.Join(state.KeyPath, keyName),
		IndexMacro3("", "retep", pubTitle, "", IndexDefinition)+
			IndexMacro3("pgfkeys", "retep", pubTitle, "", IndexDefinition)+
			comment)

	return ""
	//if comment != "" {
	//	doc := GetDocument(ctx)
	//	doc.Minisec(colorName, comment)
	//
	//	Strip comment out of listing
	//state := GetState(ctx)
	//state.RawLine = strings.TrimSuffix(state.RawLine, s[6])
	//}
	//return IndexMacro("", colorName, IndexDefinition) +
	//	IndexMacro("", "retep-color!"+colorName, IndexDefinition)
}
