package synopsis

const (
	inSynopsisKey = "synopsis"             // State key, true if within a SENOPSIS...END block
	synopsisKey   = "synopsis.key"         // key of current Synopsis being processed
	hasOptionsKey = "synopsis has options" // state option, true when there's already an option included
	MacroNameKey  = "MacroNameKey"         // State option to store the current macro name, if defined sets the initial name row
)

const (
	OptionsHeading = "Options"
	optionColour   = "programOption"
	macroPrefix    = "src:macro:def:"
)

const (
	BlankItem   = "blank item"
	Description = "description"
	Example     = "example"
	ExampleTT   = "example tt"
	Format      = "format"
	Function    = "function"
	Heading     = "heading"
	Item        = "item"
	Name        = "name"
	Note        = "note"
	OnEntry     = "on entry"
	OnExit      = "on exit"
	Remarks     = "remarks"
	SeeAlso     = "see also"
	Short       = "short"
	Syntax      = "syntax"
	SyntaxTT    = "syntax tt"
	Timing      = "timing"
)

const (
	Blank    = "blank"
	OnEntry1 = "onentry"
	OnEntry2 = "entry"
	OnExit1  = "onexit"
	OnExit2  = "exit"
	Option   = "option"
	Optional = "optional"
	See      = "see"
)

// convertType converts the short version of keys to the ones supported in retep-programming.sty
func convertType(s string) string {
	switch s {
	// Capture "" as well as shorthand for BlankItem
	case Blank, "":
		return BlankItem

	// Example is valid but we translate it to TT
	case Example:
		return ExampleTT

	case OnEntry1, OnEntry2:
		return OnEntry

	case OnExit1, OnExit2:
		return OnExit

		// These are all Item's
	case Option, Optional:
		return Item

	case See:
		return SeeAlso

	// Syntax is valid but we translate it to TT
	case Syntax:
		return SyntaxTT

	default:
		return s
	}
}
