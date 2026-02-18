package synopsis

import (
	state2 "github.com/peter-mount/retep/go/state"
	"github.com/peter-mount/retep/go/util"
	"strconv"
	"testing"
)

func TestSynopsis_orderEntries(t *testing.T) {
	type srcStruct struct {
		key        string
		finalOrder int
	}

	// Source data in some pseudo random order, e.g. how it could be ordered in a .sty file
	src := []srcStruct{
		{Syntax, 3},
		{Name, 0},
		{Description, 2},
		{See, 7},
		{Option, 4},
		{Function, 1},
		{Option, 5},
		{Optional, 6},
	}

	state := state2.NewState("test")

	// Create a synopsis and add the lines in src
	s := NewSynopsis("example", state)
	for i, e := range src {
		s.addCommand(i, util.Join(" ", "%%", e.key, "Test "+strconv.Itoa(i)))
	}

	// Run the function being tested
	s.sortCommands()

	for i, e := range s.commands {
		srcLine := src[e.lineNo]
		t.Run(srcLine.key, func(t *testing.T) {
			name := getLineKey(e.line)
			if name != srcLine.key {
				t.Errorf("Incorrect key, got %q expected %q", name, srcLine.key)
			}

			if i != srcLine.finalOrder {
				t.Errorf("Entry located in wrong position, got %d expected %d", i, srcLine.finalOrder)
			}
		})
	}
}
