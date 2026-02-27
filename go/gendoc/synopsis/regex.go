package synopsis

import "github.com/peter-mount/retep/go/util/regex"

var (
	startSynopsisDef = regex.New().
				StartOfLine().Append(`%%`).WhiteSpace().
				Append(`SYNOPSIS`).
				WhiteSpace().EndOfLine().
				MustCompile()

	endSynopsisDef = regex.New().
			StartOfLine().Append(`%%`).WhiteSpace().
			Append(`END`).
			WhiteSpace().EndOfLine().
			MustCompile()

	pSynopsisEntryName int
	pSynopsisEntryText int
	synopsisEntry      = regex.New().
		//
		StartOfLine().Append(`%%`).
		//
		WhiteSpace().
		OneOf(&pSynopsisEntryName,
			// These are those entries which take a single parameter, the text
			BlankItem, Blank,
			Description,
			ExampleTT, Example,
			Format,
			Function,
			Heading,
			Name,
			Note,
			OnEntry, OnExit1, OnExit2,
			OnExit, OnExit1, OnExit2,
			Remarks,
			SeeAlso, See,
			Short,
			SyntaxTT, Syntax,
			Timing,
		).
		//
		WhiteSpace().
		Group(&pSynopsisEntryText).Append(`.+`).End().
		//
		WhiteSpace().EndOfLine().
		MustCompile()

	pSynopsisEntry2Name  int
	pSynopsisEntry2Label int
	pSynopsisEntry2Text  int
	synopsisEntry2       = regex.New().
		//
		StartOfLine().Append(`%%`).
		//
		WhiteSpace().
		OneOf(&pSynopsisEntry2Name,
			// These are those entries which two parameters, the label and the text
			Item,
			Optional,
			Option,
		).
		// option label within {}
		WhiteSpace().
		Group(nil).
		Append(`\{`).
		Group(&pSynopsisEntry2Label).Append(`[^\}]+`).End().
		Append(`\}`).
		End().
		//
		WhiteSpace().
		Group(&pSynopsisEntry2Text).Append(`.+`).End().
		WhiteSpace().EndOfLine().
		MustCompile()

	pSynopsisRefType   int
	pSynopsisRefPrefix int
	pSynopsisRefLabel  int
	synopsisRef        = regex.New().
				OptionalGroup(&pSynopsisRefPrefix).Append(`[a-zA-Z0-9+]+`).Append(`~?`).End().
				OneOf(&pSynopsisRefType, `\vref`, `\vpageref`).
				Append(`\{`).
				Group(&pSynopsisRefLabel).Append(`[a-zA-Z0-9@:_ ]+`).End().
				Append(`\}`).
				MustCompile()
)
