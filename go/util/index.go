package util

import (
	"strings"
)

// EscapeIndexTitle ensures that the title for \index is valid
//
// title the title text
// titleStyle the style of the title, "" if none
// sortPrefix is prepended to the last entry in the ! chain to affect sorting
func EscapeIndexTitle(title, titleStyle, sortPrefix string) string {
	// Escape and @ or |. If we need ! then that needs to be escaped
	// by the caller as we need ! for category separation
	title = strings.ReplaceAll(title, "@", `"@`)
	title = strings.ReplaceAll(title, "|", `"|`)

	// Unescape \ if title has already been escaped by something previously
	title = strings.ReplaceAll(title, `\textbackslash `, `\`)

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
		a = strings.ReplaceAll(a, `\`, `\textbackslash `)
		if b != a {
			// Add titleStyle
			if lastEntry && titleStyle != "" {
				if strings.HasSuffix(titleStyle, "{") {
					a = titleStyle + a + "}"
				} else {
					a = titleStyle + a
				}
			}

			// They differ, so \ was there, so include it
			s[i] = b + "@" + a
		}

		// strip sortPrefix if defined prepended to the last entry in the chain
		if sortPrefix != "" && i == len(s)-1 {
			s[i] = strings.TrimPrefix(s[i], sortPrefix)
		}
	}
	return strings.Join(s, "!")
}

func IsMacroPublic(macroName string) (bool, string) {
	if strings.Contains(macroName, "*") {
		return false, `\emph{`
	}
	return true, ""
}
