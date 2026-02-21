package report

import (
	"github.com/peter-mount/retep/go/util"
	"strings"
)

type reportRow struct {
	sec       *reportSection
	idx       int
	cols      []string
	separator bool
}

func (l *reportRow) size() int {
	return len(l.cols)
}

func (l *reportRow) get(i int) string {
	return l.cols[i]
}

func (l *reportRow) write(w *util.Writer) {
	switch {
	case l.separator:
		l.sec.class = "sep"
	default:
		if l.sec.class != "" {
			w.Writef("<tr class=\"%s\">", l.sec.class)
		} else {
			w.Writef("<tr>")
		}
		l.sec.class = ""

		for ci, c := range l.cols {
			cl := "right"
			if l.sec.isLeft(ci) {
				cl = "left"
			}
			w.Writef("<td class=\"%s\">", cl)
			if strings.HasPrefix(c, "/") || strings.HasPrefix(c, "./") {
				sn := strings.SplitN(c, ":", 2)
				switch {
				case ci == 0 && l.sec.title == "Files read":
					w.Writef("<a name=\"%s\"></a>%s", sn[0], c)

				case len(sn) == 1:
					w.Writef("<a href=\"#%s\">%s</a>", sn[0], sn[0])

				default:
					w.Writef("<a href=\"#%s\">%s</a>:%s", sn[0], sn[0], sn[1])
				}
			} else {
				w.Writef("%s", c)
			}
			w.Writef("</td>")
		}
		w.Writeln("</tr>")
	}
}
