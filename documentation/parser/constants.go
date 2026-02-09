package parser

const (
	DefineMacro      = "%%DEFINE "
	RegexMacroPrefix = "%%REGEXMACRO "

	SquarePattern = `\[([^}]+)\]`
	BracePattern  = `\{([^}]+)\}`

	IndexDefinition = "indexdefinition"
)

var (
	regexMacros []*RegexMacro

	macros = []string{
		`
\def\macroPrivDef#1{%
	\index[private]{#1@\textbackslash#1|indexdefinition}%
	\index{#1@\textbackslash#1|indexdefinition}%
}
\def\macroPubDef#1{%
	\index[public]{#1@\textbackslash#1|indexdefinition}%
	\index{#1@\textbackslash#1|indexdefinition}%
}`,
	}

	defaultRegexes = [][]string{
		// public macros
		{`\macroPubDef`, `\\def\\([a-zA-Z]+)[\\\{\[# ]`, ""},
		// private macros
		{`\macroPrivDef`, `\\def\\([a-zA-Z@]+)[\\\{\[# ]`, "@"},
	}
)
