package synopsis

import (
	regex2 "github.com/peter-mount/retep/go/regex"
	"github.com/peter-mount/retep/go/util/builder"
	"github.com/peter-mount/retep/go/util/regex"
	"strings"
)

var (
	pOptionRegexName int
	optionRegex      = regex.New().
				Append(`\\?`).
				Group(&pOptionRegexName).Append(`[a-zA-Z0-9@~#]+`).End().
				MustCompile()
)

// parseOption populates the options map and enforce options as being unique
func (s *Synopsis) parseOption(line string) {
	match := synopsisEntry2.FindStringSubmatch(line)
	if match == nil {
		return
	}

	name, label := match[pSynopsisEntry2Name], match[pSynopsisEntry2Label]

	switch name {
	case Option, Optional:
		opt := strings.TrimSpace(label)
		if _, exists := s.options[opt]; exists {
			panic(s.state.Errorf("option %q already defined", opt))
		}
		s.options[opt] = name == Optional
	}
}

func (s *Synopsis) HasOption(opt string) bool {
	_, exists := s.options[opt]
	return exists
}

// optionMatcher highlights options
// src string to check
// b builder to append to
// returns true if we have handles src, false if caller should handle it
func (s *Synopsis) optionMatcher(src string, b builder.Builder) bool {
	regex2.Replace(src,
		optionRegex,
		func(s string) {
			b.Macro(s)
		}, func(match []string) {
			if s.HasOption(match[pOptionRegexName]) {
				// 0 here is the entire text matched not just the option name
				b.Brace()
				s.formatOption(match[0], b)
				b.End()
			} else {
				b.Macro(match[0]) // 0 here is the entire text matched not just the option name
			}
		})

	return true
}

func (s *Synopsis) formatOption(opt string, b builder.Builder) builder.Builder {
	if optional, exists := s.options[opt]; exists {
		b.Color(optionColour)
		if optional {
			b.ItShape()
		}
	}

	return b.Macro(opt)
}
