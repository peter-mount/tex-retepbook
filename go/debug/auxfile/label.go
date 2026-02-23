package auxfile

import (
	"context"
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/regex"
	"sort"
	"strconv"
	"strings"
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
	Type    string // Ref type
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

	if i := strings.Index(label.Ref, ":"); i > -1 {
		label.Type = knownPrefixes[label.Ref[:i]]
	}
	if label.Type == "" {
		label.Type = "Unknown"
	}

	return label
}

func newlabel(ctx context.Context) error {
	aux := GetAux(ctx)

	if label := createLabel(aux.LineNo(), aux.Line()); label != nil {
		if util.IsVerbose() {
			aux.Printf("NewLabel %q %q %q %q",
				label.Ref,
				label.Section,
				label.Page,
				label.Text)
		}

		aux.labels.Replace(label.Ref, func(key string, u util.List[*Label]) util.List[*Label] {
			u.Add(label)
			return u
		})
	}

	return nil
}

var (
	skipLabelSuffixes = []string{
		// No idea on these but there are a lot of them
		"@vr", "@xvr",
		"@vn",
	}

	knownPrefixes = map[string]string{
		"ch":  "Chapter",
		"fig": "Figure",
		"lst": "Listing",
		"sec": "Section",
		"tab": "Table",
	}
)

func (a *Aux) labelList() [][][]string {
	e := a.extractLabels(1,
		func(l *Label) bool {
			ref := l.Ref
			for _, s := range skipLabelSuffixes {
				if strings.HasSuffix(ref, s) {
					return false
				}
			}

			return true
		})
	e = sortLabels(e)
	return generateLabels(e)
}

func (a *Aux) duplicatedLabels() [][][]string {
	e := a.extractLabels(2, nil)
	e = sortLabels(e)
	ret := generateLabels(e)
	return ret
}

func (a *Aux) extractLabels(minSize int, filter func(*Label) bool) [][]*Label {
	var r [][]*Label

	_ = a.labels.ForEachSortedInsensitiveKey(func(_ string, u util.List[*Label]) error {
		if u.Size() < minSize {
			return nil
		}

		var b []*Label
		_ = u.ForEach(func(l *Label) error {
			if filter == nil || filter(l) {
				b = append(b, l)
			}
			return nil
		})
		if len(b) > 0 {
			r = append(r, b)
		}
		return nil
	})

	return r
}

func sortLabels(labels [][]*Label) [][]*Label {
	sort.SliceStable(labels, func(i, j int) bool {
		a, b := labels[i][0], labels[j][0]
		switch {
		case a.Type < b.Type,
			a.Type == b.Type:
			return true
		default:
			return false
		}
	})
	return labels
}
func generateLabels(labels [][]*Label) [][][]string {
	var r [][][]string

	for _, u := range labels {
		var block [][]string

		for _, l := range u {
			row := []string{
				l.Type,
				l.Ref,
				l.Section,
				l.Page,
				l.Text,
			}

			if lr := len(block) - 1; lr > -1 {
				last := block[lr]

				for _, i := range []int{0, 1, 4} {
					if row[i] == last[i] {
						row[i] = ""
					}
				}
			}

			block = append(block, row)
		}

		if len(block) > 0 {
			r = append(r, block)
		}
	}

	return r
}

var (
	duplicatedLabelsColumns = []string{"Type", "Label", "Section", "Page", "Text"}
)
