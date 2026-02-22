package auxfile

import (
	"context"
	"github.com/peter-mount/retep/go/cmd"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"strconv"
)

var (
	pLabelRef     int
	pLabelSection int
	pLabelPage    int
	pLabelText    int
	labelRegex    = regex.New().
		//
		StartOfLine().
		Append(`\\newlabel`).
		Append(`\{`).Group(&pLabelRef).Append(`[^}]+`).End().Append(`\}`).
		Append(`\{`).
		// Section number eg 2 2.1 2.2.1 etc
		Append(`\{`).Group(&pLabelSection).Append(`[^\}]*`).End().Append(`\}`).
		Append(`\{`).Group(&pLabelPage).Append(`[^\}]*`).End().Append(`\}`).
		// This is not present on every label
		OptionalGroup(nil).Append(`\{`).Group(&pLabelText).Append(`[^\}]*`).End().Append(`\}`).End().
		// Next is {chapter.}
		//OptionalGroup(nil).Append(`\{`).Group(&pLabelUnk1).Append(`[^\}]*`).End().Append(`\}`).End().
		// Then {}
		//OptionalGroup(nil).Append(`\{`).Group(&pLabelUnk2).Append(`[^\}]*`).End().Append(`\}`).End().
		//Append(`\}`).
		MustCompile()
)

type Label struct {
	Id      string // Unique ID
	LineNo  int    // Line no in auxfile file
	Ref     string // Label ref
	Section string // Section or ""
	Page    string // Page or ""
	Text    string // Text or ""
}

func createLabel(i int, s string) *Label {
	match := labelRegex.FindStringSubmatch(s)
	if match == nil {
		return nil
	}
	label := &Label{
		LineNo:  i,
		Ref:     match[pLabelRef],
		Section: match[pLabelSection],
		Page:    match[pLabelPage],
		Text:    match[pLabelText],
	}

	// Id unique to this instance, hence ref & aux file line number
	label.Id = util.GenID(label.Ref + strconv.Itoa(i))

	return label
}

func newlabel(ctx context.Context) error {
	aux := GetAux(ctx)

	if label := createLabel(aux.LineNo(), aux.Line()); label != nil {
		if cmd.IsVerbose() {
			aux.Printf("NewLabel %q %q %q %q",
				label.Ref,
				label.Section,
				label.Page,
				label.Text)
		}

		aux.Labels.Replace(label.Ref, func(key string, u util.List[*Label]) util.List[*Label] {
			u.Add(label)
			return u
		})
	}

	return nil
}

func (a *Aux) DuplicatedLabels() [][][]string {
	var r [][][]string

	_ = a.Labels.ForEachSortedInsensitiveKey(func(_ string, u util.List[*Label]) error {
		if u.Size() > 1 {
			var block [][]string

			_ = u.ForEach(func(l *Label) error {
				row := []string{
					l.Ref,
					l.Section,
					l.Page,
					l.Text,
					a.LineRef(l.LineNo),
				}

				if lr := len(block) - 1; lr > -1 {
					last := block[lr]

					for _, i := range []int{0, 3} {
						if row[i] == last[i] {
							row[i] = ""
						}
					}
				}

				block = append(block, row)
				return nil
			})

			r = append(r, block)
		}
		return nil
	})

	return r
}

var (
	DuplicatedLabelsColumns = []string{"Label", "Section", "Page", "Text", "Location"}
)
