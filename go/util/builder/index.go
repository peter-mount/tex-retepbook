package builder

import (
	"fmt"
	"github.com/peter-mount/retep/go/util"
	"strings"
)

func (t *tex) MacroName(macroName string) Builder {
	return t.TextBF().Append(macroName).XSpace().End()
}

func (t *tex) CounterIndex(macroName, reference string) Builder {
	return t.ValueIndex("counter", macroName, reference)
}

func (t *tex) EnvironmentIndex(macroName, reference string) Builder {
	_, style := util.IsMacroPublic(macroName)
	return t.IndexMacro2("environments", macroName, style, reference).
		IndexMacro2("", "environments!"+macroName, style, reference)
}

func (t *tex) IndexMacro(name, title, reference string) Builder {
	return t.IndexMacro2(name, title, "", reference)
}

func (t *tex) IndexMacro2(name, title, titleStyle, reference string) Builder {
	return t.IndexMacro3(name, "", title, titleStyle, reference)
}

func (t *tex) IndexMacro3(name, sortPrefix, title, titleStyle, reference string) Builder {
	t.Index()

	if name != "" {
		t.Square().Append(name).End()
	}

	if strings.Contains(title, "addappendix") {
		fmt.Printf("\n{\ntitle:`%s`,\nwant:`%s`,\n},\n", title, util.EscapeIndexTitle(title, titleStyle, sortPrefix))
	}
	// The title escaped to be valid in \index
	t.Brace().Macro(util.EscapeIndexTitle(title, titleStyle, sortPrefix))
	if reference != "" {
		t.Macro(`|` + reference)
	}
	t.End()

	return t
}

func (t *tex) LengthIndex(macroName, reference string) Builder {
	return t.ValueIndex("dimension", macroName, reference)
}

func (t *tex) MacroIndex(macroName, reference string) Builder {
	// Determine which index this goes under
	isPublic, titleStyle := util.IsMacroPublic(macroName)

	// Only public macros go into the main index to remove clutter
	if isPublic {
		t.IndexMacro2("", macroName, titleStyle, reference)
	}

	// All go into the macros index
	t.IndexMacro2("macros", macroName, titleStyle, reference)

	return t
}

func (t *tex) ValueIndex(group, macroName, reference string) Builder {
	_, style := util.IsMacroPublic(macroName)
	title := util.Join("!", group, macroName)
	return t.
		IndexMacro2("values", title, style, reference).
		IndexMacro2("", macroName, style, reference)
}
