package parser

import (
	"context"
	"regexp"
	"strings"
)

var (
	macroPubRegDef  = regexp.MustCompile(`\\def(\\[a-zA-Z]+)[\\\{\[# ]`)
	macroPrivRegDef = regexp.MustCompile(`\\def(\\[a-zA-Z@]+)[\\\{\[# ]`)
)

func MacroDefinitonsPhase1(a Task) Task {
	return a.Then(func(ctx context.Context) error {
		// Needed for IndexMacro to index @ symbols
		GetIndex(ctx).AddDef(`\def\escapeAt{@}`)

		RegisterRegexImpl(&RegexMacro{Regex: macroPrivRegDef, Impl: macroDefinition, MustContain: "@"})
		RegisterRegexImpl(&RegexMacro{Regex: macroPubRegDef, Impl: macroDefinition})
		return nil
	})
}

func macroDefinition(s []string) string {
	macroName := s[1]
	macroType := "public"
	if strings.Contains(macroName, "@") {
		macroType = "private"
	}
	return IndexMacro("", macroName, IndexDefinition) +
		IndexMacro(macroType, macroName, IndexDefinition)
}

func IndexMacro(name, title, reference string) string {
	// Encode title so that it's makeindex friendly
	s := strings.Split(title, "!")
	for i, a := range s {
		// Strip out \ and @ from sort key
		b := strings.ReplaceAll(a, `\`, ``)
		b = strings.ReplaceAll(b, `@`, ``)

		// In the text replace \ with  \textbackslash
		a = strings.ReplaceAll(a, `\`, `\textbackslash{}`)
		// and escape @
		a = strings.ReplaceAll(a, `@`, `\escapeAt{}`)
		// Now form the new entry
		s[i] = b + "@" + a
	}
	title = strings.Join(s, "!")

	s = []string{`\index`}
	if name != "" {
		s = append(s, "[", name, "]")
	}
	s = append(s, "{", title)
	if reference != "" {
		s = append(s, "|", reference)
	}
	return strings.Join(append(s, "}"), "")
}
