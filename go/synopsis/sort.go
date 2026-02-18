package synopsis

import (
	"github.com/peter-mount/retep/go/util/regex"
	"sort"
)

var (
	pOrderKey     int
	orderKeyRegex = regex.New().
		//
		StartOfLine().Append(`%%`).
		WhiteSpace().
		Group(&pOrderKey).Append(`[a-zA-Z]+`).End().
		WhiteSpace().
		// Rest of line we do not care about
		MustCompile()
)

func getLineKey(line string) string {
	match := orderKeyRegex.FindStringSubmatch(line)
	if match == nil {
		return ""
	}
	return match[pOrderKey]
}

// sortCommands orders the commands based on the key name to enforce a common ordering.
//
// Name, Function, Description, Syntax, Options, others... See Also
func (s *Synopsis) sortCommands() {
	// Set the weights
	for _, cmd := range s.commands {
		switch getLineKey(cmd.line) {
		case Name:
			cmd.weight = 10

		case Function:
			cmd.weight = 20

		case Description:
			cmd.weight = 30

		case Syntax:
			cmd.weight = 40

		case Option, Optional:
			cmd.weight = 50

		// Place at the end
		case See, SeeAlso:
			cmd.weight = 100

		default:
			cmd.weight = 90
		}
	}

	// Sort by the weight. SliceStable ensures that entries of equal weight keep their original order
	sort.SliceStable(s.commands, func(i, j int) bool {
		return s.commands[i].weight < s.commands[j].weight
	})
}
