package debug

import "strings"

func SkipFile(s string) bool {
	return strings.HasSuffix(s, ".mw") ||
		strings.HasSuffix(s, ".aux")
}
