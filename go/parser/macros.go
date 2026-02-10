package parser

import (
	"context"
	"regexp"
	"strings"
)

var (
	macroPubRegDef  = regexp.MustCompile(`\\def(\\[a-zA-Z]+)[\\{[# \t]?` + `[^%]*` + CommentPattern)
	macroPrivRegDef = regexp.MustCompile(`\\def(\\[a-zA-Z@]+)[\\{[# \t]?` + `[^%]*` + CommentPattern)
	refMacroDef     = regexp.MustCompile(`%%REFMACRO ` + BraceCapturePattern + `+`)
)

func MacroDefinitionsPhase1(a Task) Task {
	return a.Then(func(_ context.Context) error {
		RegisterRegexImpl(&RegexMacro{Regex: macroPrivRegDef, Impl: macroDefinition, MustContain: "@"})
		RegisterRegexImpl(&RegexMacro{Regex: macroPubRegDef, Impl: macroDefinition})
		RegisterRegexImpl(&RegexMacro{Regex: refMacroDef, Impl: macroReference})
		return nil
	})
}

func macroDefinition(ctx context.Context, s []string) string {
	macroName, comment := s[1], s[3]
	if comment != "" {
		doc := GetDocument(ctx)
		doc.Minisec(EscapeBackslash(macroName), comment)
	}

	return macroIndexDefinition(ctx, s[1], IndexDefinition)
}

func macroReference(ctx context.Context, s []string) string {
	var r []string

	for _, macro := range s[1:] {
		idx := macroIndexDefinition(ctx, macro, "")
		if idx != "" {
			r = append(r, idx)
		}
	}

	return strings.Join(r, "")
}

func macroIndexDefinition(_ context.Context, macroName, reference string) string {
	// Determine which index this goes under
	isPublic := true
	titleStyle := ""
	if strings.Contains(macroName, "@") {
		// private macros (those with @) are emphasized.
		// NB: IndexMacro2 will add the trailing }
		titleStyle = `\emph{`
		isPublic = false
	}

	var r []string

	// Only public macros go into the main index to remove clutter
	if isPublic {
		r = append(r, IndexMacro2("", macroName, titleStyle, reference))
	}

	// All go into the macros index
	r = append(r, IndexMacro2("macros", macroName, titleStyle, reference))

	return strings.Join(r, "")
}

// IndexMacro generates a Tex index macro.
//
//	name		The name of index, "" for main
//	title		The title
//	reference	Optional reference macro, e.g. "indexdefinition" or "see{hello world}"
//
// Name is processed to make it makeindex friendly.
//
//	@ and | are escaped.
//	! indicates grouping level. use "! for an implicit !
//	\ is converted to \textbackslash but removed from the sorting so \macro sorts as macro not symbols
//	\@ at the start of the title or group name is stripped so \@macro is the same as \macro and sorts as such
func IndexMacro(name, title, reference string) string {
	return IndexMacro2(name, title, "", reference)
}

// IndexMacro2 is the same as IndexMacro but takes a titleStyle which if not "" is prefixed to the title.
// If titleStyle ends with "{" then IndexMacro2 will append "}" to the title as well to make it syntatically correct.
func IndexMacro2(name, title, titleStyle, reference string) string {
	return IndexMacro3(name, "", title, titleStyle, reference)
}

func IndexMacro3(name, sortPrefix, title, titleStyle, reference string) string {
	// Escape and @ or |. If we need ! then that needs to be escaped
	// by the caller as we need ! for category separation
	title = strings.ReplaceAll(title, "@", `"@`)
	title = strings.ReplaceAll(title, "|", `"|`)

	// Now encode title to handle \ so we don't sort against it
	s := strings.Split(title, "!")
	for i, a := range s {
		lastEntry := i == len(s)-1
		b := a

		// Strip @ from b. Note "@ here as it's escaped
		b = strings.ReplaceAll(b, `"@`, ``)

		// Seems makeindex doesn't like / in sorting keys
		b = strings.ReplaceAll(b, `/`, ``)

		// Encode \ so that we sort without it but include it in the text
		b = strings.ReplaceAll(b, `\`, ``)
		a = strings.ReplaceAll(a, `\`, `\textbackslash{}`)
		if b != a {
			// Add titleStyle
			if lastEntry && titleStyle != "" {
				if strings.HasSuffix(titleStyle, "{") {
					a = titleStyle + a + "}"
				} else {
					a = titleStyle + a
				}
			}

			// strip sortPrefix if defined
			if sortPrefix != "" {
				b = strings.TrimPrefix(b, sortPrefix)
			}

			// They differ, so \ was there, so include it
			s[i] = b + "@" + a
		}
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
	s = append(s, "}")
	return strings.Join(s, "")
}
