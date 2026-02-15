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
		LongTable(
			builder.ColDef().
				P("3cm").
				P("5.5cm"),
			//Left(),
			//SepFill(),
			"Requirements for "+reqs.Type()+" "+packageName,
			"tab:src:"+packageName+":requirements").
		// Headers
		Hline().NL().
		Append("Package").TabCellBreak().Append("Options").TabRowEnd().NL().
		Hline().NL().
		EndFirstHead().NL().
		Hline().NL().
		Append("Package").TabCellBreak().Append("Options").TabRowEnd().NL().
		Hline().NL().
		EndHead().NL().
		// Footers
		Hline().NL().
		EndFoot().NL().
		Hline().NL().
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
				b.TextBF().Append(topic).End()

			// Normal if we used \RequirePackage
			case req.Required:
				// Leave as-is
				b.Append(topic)

			// Italic names if we used \usepackage
			default:
				b.TextIT().Append(topic).End()
			}

			b.
				TabCellBreak().
				Append(opt).
				TabRowEnd().
				NL()

			firstOpt = false
		}
	})
}
