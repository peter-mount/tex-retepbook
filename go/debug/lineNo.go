package debug

import (
	"github.com/peter-mount/retep/go/util/regex"
	"strconv"
)

var (
	pLineNo     int
	pLineText   int
	lineNoRegex = regex.New().
			StartOfLine().
			Append(`l\.`).
			Group(&pLineNo).Append(`[0-9]+`).End().
			WhiteSpace().
			Group(&pLineText).Append(`.+`).End().
			EndOfLine().
			MustCompile()
)

// GetLineNo returns the line number and text from the line.
// The line is of the format "L.nnn text".
// Line number LineNotFound is returned for no match
func GetLineNo(s string) (int, string) {
	match := lineNoRegex.FindStringSubmatch(s)
	if match != nil {
		// err!=nil should never occur as regex is just digits but test just in case
		if i, err := strconv.Atoi(match[pLineNo]); err == nil {
			return i, match[pLineText]
		}
	}

	return LineNotFound, ""
}
