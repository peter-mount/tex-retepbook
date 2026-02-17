package state

import (
	"context"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/task"
)

// SectionLevel of the document
type SectionLevel struct {
	// Name of this section level
	Name string
	// Name of the section level above this, or this one if the root
	Up string
	// Name of the section level below this, or this one if the leaf
	Down string
}

var (
	// The section levels available to a file.
	// The top is section whilst the bottom is minisec.
	sectionLevels = map[string]SectionLevel{
		"section":       {Name: "section", Up: "section", Down: "subsection"},
		"subsection":    {Name: "subsection", Up: "section", Down: "subsubsection"},
		"subsubsection": {Name: "subsubsection", Up: "section", Down: "minisec"},
		"minisec":       {Name: "minisec", Up: "subsubsection", Down: "minisec"},
		// Used as the initial state but once moved down it gets kept section or below.
		// Used on a fresh state so that if a section is created by a macro it gets xx.1 rather than xx.0.1 etc
		"chapter": {Name: "chapter", Up: "section", Down: "section"},
	}
)

func (w *State) GetSectionLevel() SectionLevel {
	return w.sectionLevel
}

func (w *State) MoveDownSection() SectionLevel {
	w.sectionLevel = sectionLevels[w.sectionLevel.Down]
	return w.sectionLevel
}

func (w *State) MoveUpSection() SectionLevel {
	w.sectionLevel = sectionLevels[w.sectionLevel.Up]
	return w.sectionLevel
}

// SetSectionLevel sets the SectionLevel.
// part and chapter get replaced by section.
// paragraph and subparagraph get replaced by minisec
func (w *State) SetSectionLevel(l string) *State {
	if l[0] == '\\' {
		l = l[1:]
	}

	switch l {
	// Force part or chapter to section
	case "part", "chapter":
		l = "section"

	case "section", "subsection", "subsubsection", "minisec":

	case "paragraph", "subparagraph":
		l = "minisec"

	default:
		panic(w.Errorf("Unsupported section level %q", l))
	}

	sl, exists := sectionLevels[l]
	if !exists {
		panic(w.Errorf("Invalid section level %q", l))
	}

	w.sectionLevel = sl
	return w
}

func (w *State) AddSection(b builder.Builder) builder.Builder {
	return b.SectionType(w.GetSectionLevel().Down)
}

func (w *State) RunWithinSection(ctx context.Context, f task.Task) error {
	old := w.GetSectionLevel()
	defer func() {
		w.SetSectionLevel(old.Name)
	}()
	return f.Do(ctx)
}
