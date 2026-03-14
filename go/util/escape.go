package util

import "strings"

var (
	escapeSequence = []texEscape{
		{find: "\n", replace: `\\`},
		// Do \ first, so it doesn't break the following items
		{find: `\`, replace: TextBackSlash + ` `, noRepair: true},
		{find: TextBackSlash + ` ` + TextBackSlash + ` `, replace: `\\`, noRepair: true},
		// Reserved characters
		{find: `#`, replace: `\#`},
		{find: `$`, replace: `\$`},
		{find: `%`, replace: `\%`},
		{find: `{`, replace: `\{`},
		{find: `}`, replace: `\}`},
		{find: `[`, replace: `{[}`}, // {[} not \\[ as latter is shorthand for displaymath env
		{find: `]`, replace: `{]}`}, // {]} not \\] as latter is shorthand for displaymath env
		{find: `~`, replace: TextAsciiTilde + ` `},
		{find: `^`, replace: TextAsciiCircum + ` `},
		{find: `...`, replace: Dots + ` `},
		//
		//{macro: `\\`},
		//
		{macro: `TeX`}, {macro: `LaTeX`},
		{macro: `eg`}, {macro: `etc`},
	}
)

// TexEscape escapes s so it has no reserved characters
func TexEscape(s string) string {
	for _, p := range escapeSequence {
		s = p.Replace(s)
	}
	return s
}

type texEscape struct {
	macro    string
	find     string
	replace  string
	noRepair bool // true then do not repair
}

func (te texEscape) Replace(s string) string {
	n := s

	if te.macro != "" {
		te.find = TextBackSlash + ` ` + te.macro
		te.replace = `\` + te.macro
	}

	// Look for "\textbackslash {" which is where we've escaped "\{" externally and revert it
	if !te.noRepair {
		n = strings.ReplaceAll(n, TextBackSlash+" "+te.find, te.find)
	}

	n = strings.ReplaceAll(n, te.find, te.replace)

	// If we have changed, and we have not disabled it,
	// revert if the replacement is prefixed with \
	// e.g. % -> \%, but \% needs to stay the same and not become \\%
	//if !te.noRepair && n != s {
	//	n = strings.ReplaceAll(s, `\`+te.replace, te.replace)
	//}

	return n
}
