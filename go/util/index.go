package util

import (
	"strings"
)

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

// MacroIndex returns \index to enable a macro to be indexed in the correct locations
func MacroIndex(macroName, reference string) string {
	// Determine which index this goes under
	isPublic, titleStyle := IsMacroPublic(macroName)

	var r []string

	// Only public macros go into the main index to remove clutter
	if isPublic {
		r = append(r, IndexMacro2("", macroName, titleStyle, reference))
	}

	// All go into the macros index
	r = append(r, IndexMacro2("macros", macroName, titleStyle, reference))

	return strings.Join(r, "")
}

// EnvironmentIndex returns \index to enable a macro to be indexed in the correct locations
func EnvironmentIndex(macroName, reference string) string {
	_, style := IsMacroPublic(macroName)
	return Join("",
		IndexMacro2("environments", macroName, style, reference),
		IndexMacro2("", "environments!"+macroName, style, reference),
	)
}

func LengthIndex(macroName, reference string) string {
	_, style := IsMacroPublic(macroName)
	return Join("",
		IndexMacro2("dimensions", macroName, style, reference),
		IndexMacro2("", macroName, style, reference),
	)
}

func IsMacroPublic(macroName string) (bool, string) {
	if strings.Contains(macroName, "*") {
		return false, `\emph{`
	}
	return true, ""
}
