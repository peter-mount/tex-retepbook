package parser

import (
	"strings"
)

func (w *Writer) ParseLine(line string) (err error) {
	trimmed := strings.TrimSpace(line)

	switch {
	case HasPrefix(trimmed, defineMacro):
		w.index.
			AddDef("% From " + w.srcFile).
			AddDef(trimmed[len(defineMacro):])

	case HasPrefix(trimmed, regexMacro):
		return w.ParseRegex(trimmed)

	// Blank line for the documentation text
	case trimmed == "%%",
		trimmed == "#%%":
		w.Writeln()

	// %%% means everything after the %%% as-is, although we do trim trailimg space
	case strings.HasPrefix(trimmed, "%%%"):
		w.Writeln(trimmed[3:])

	// Lines starting with %% are documentation text
	case HasPrefix(trimmed, "%%"):
		w.Writeln(strings.TrimSpace(trimmed[2:]))

	// Lines starting #%% are also documentation, e.g. Makefile, shell scripts etc
	case HasPrefix(trimmed, "#%%"):
		w.Writeln(strings.TrimSpace(trimmed[3:]))

	default:
		matches := w.ScanRegex(trimmed)

		switch {
		// Index defined macros
		case HasPrefix(trimmed, `\def\`):
			matches = append(matches, `\macroDef{`+w.MacroName(trimmed, 4)+"}")
		case HasPrefix(trimmed, `\newif\`):
			matches = append(matches, `\macroDef{`+w.MacroName(trimmed, 6)+"}")

		}

		if len(matches) == 0 {
			w.Listing(line)
		} else {
			w.ListingRef(line, strings.Join(matches, ""))
		}
	}

	return
}
