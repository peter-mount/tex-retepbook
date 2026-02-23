package regex

import (
	"regexp"
)

// Replace runs through a string with a regexp and calls nomatch for text not matched and matched for text that did match.
func Replace(src string, regexp *regexp.Regexp, nomatch func(string), matched func([]string)) {
	matches := regexp.FindAllStringSubmatch(src, -1)
	if matches == nil {
		// No match then send the entire string to nomatch
		nomatch(src)
		return
	}

	p := 0
	for matchId, match := range regexp.FindAllStringIndex(src, -1) {
		// Append everything up to the start of this match to nomatch
		if p < match[0] {
			nomatch(src[p:match[0]])
		}
		p = match[1]

		// Call matched for the match
		matched(matches[matchId])
	}

	// Append anything remaining after the last match to nomatch
	if p < len(src) {
		nomatch(src[p:])
	}
}
