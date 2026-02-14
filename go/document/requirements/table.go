package requirements

import (
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/builder"
	"strings"
)

func Table(w *util.Writer, packageName string) {
	reqs := Get(packageName)

	if reqs.IsEmpty() {
		return
	}

	b := builder.TeX().
		// add cont... on start of new page
		TopicSetContinuationCode().
		Space().TextIT().Append("cont").Dots().End().
		End().
		//
		TopicLongTable(
			builder.ColDef().
				TopicLongTable().
				P("3cm").
				Left().
				SepFill(),
			"Requirements for "+reqs.Type()+" "+packageName,
			"tab:src:"+packageName+":requirements").
		// Headers
		Hline().NL().
		Append("Package").TabCellBreak().Append("Options").TabRowEnd().Hline().
		EndFirstHead().
		Hline().NL().
		Append("Package").TabCellBreak().Append("Options").TabRowEnd().Hline().
		Hline().EndHead().
		// Footers
		Hline().EndFoot().
		Hline().EndLastFoot().
		// Table content
		Using(func(b builder.Builder) builder.Builder {
			requirementTableRows(b, reqs)
			return b
		}).
		// End the table
		End().NL()

	w.Writeln(b.Build())
}

func requirementTableRows(b builder.Builder, reqs *Requirements) {
	reqs.ForEach(func(req Requirement) {
		firstOpt := true
		for _, opt := range req.Options {
			opt = strings.TrimSpace(opt)
			topic := req.Package
			switch {
			// Not the first then show a blank
			case !firstOpt:
				topic = ""

			// Bold and link to our own packages
			case PackageDefined(req.Package):
				b.BFSeries()

			// Normal if we used \RequirePackage
			case req.Required:
				// Leave as-is

			// Italic names if we used \usepackage
			default:
				b.ItShape()
			}

			b.
				Topic(topic).
				TabCellBreak().
				Append(opt).
				TabRowEnd().
				NL()

			firstOpt = false
		}
	})
}
