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
	return a.Then(func(_ context.Context) error {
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
	// Escape and @ or |. If we need ! then that needs to be escaped
	// by the caller as we need ! for category separation
	title = strings.ReplaceAll(title, "@", `"@`)
	title = strings.ReplaceAll(title, "|", `"|`)

	// Now encode title to handle \ so we don't sort against it
	s := strings.Split(title, "!")
	for i, a := range s {
		// Encode \ so that we sort without it but include it in the text
		b := strings.ReplaceAll(a, `\`, ``)
		a = strings.ReplaceAll(a, `\`, `\textbackslash{}`)
		if b != a {
			// They differ, so \ was there, so include it
			s[i] = b + "@" + a
		}
		/*
			// Strip out \ and @ from sort key
			b := strings.ReplaceAll(a, `\`, ``)
			b = strings.ReplaceAll(b, `@`, ``)

			// In the text replace \ with  \textbackslash
			a = strings.ReplaceAll(a, `\`, `\textbackslash{}`)
			// and escape @
			a = strings.ReplaceAll(a, `@`, `\escapeAt{}`)
			// Now form the new entry
			s[i] = b + "@" + a
		*/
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
