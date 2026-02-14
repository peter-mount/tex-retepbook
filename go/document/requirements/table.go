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
		Append("Package").TabCellBreak().Append("Options").TabRowEnd().Hline().NL().
		EndFirstHead().NL().
		Hline().NL().
		Append("Package").TabCellBreak().Append("Options").TabRowEnd().Hline().NL().
		EndHead().NL().
		// Footers
		Hline().
		EndFoot().NL().
		Hline().
		EndLastFoot().NL().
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
		for optN, opt := range req.Options {
			firstOpt := optN == 0
			opt = strings.TrimSpace(opt)
			switch {
			// Skip blank options
			case optN > 0 && opt == "":
				continue

			// Bold and link our packages
			case firstOpt && PackageDefined(req.Package):
				b.
					BFSeries().
					Topic(req.Package)

			// Italic names if we used \usepackage
			case firstOpt && !req.Required:
				b.
					ItShape().
					Topic(req.Package)

			// Normal if we used \RequirePackage
			case firstOpt:
				b.Topic(req.Package)

			// Default show a topic
			default:
				b.Topic("")
			}

			b.TabCellBreak().
				Append(opt).
				TabRowEnd().
				NL()
		}
	})
}
