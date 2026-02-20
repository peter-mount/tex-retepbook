package util

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	LineNotFound = -1
)

// LineBuffer maintains a buffer of a fixed number of lines being processed
type LineBuffer interface {

	// GetLine returns the specific line.
	// If i is out of bounds this returns ""
	GetLine(i int) string

	// GetLines returns the lines from s to e inclusive.
	// This will ensure that s and e are within bounds but will panic if s>e
	GetLines(s, e int) []string

	// Clear the buffer
	Clear()

	// Size of the buffer. This is between 0 and MaxSize()
	Size() int

	// MaxSize of the buffer
	MaxSize() int

	// CurrentLine the current, most recently added line
	CurrentLine() string

	// FindFirst returns the first match for the given regex in the buffer
	FindFirst(regex *regexp.Regexp) (int, []string)

	// FindLast returns the last match for the given regex in the buffer
	FindLast(regex *regexp.Regexp) (int, []string)

	// FindStringSubmatch returns a match against the current line
	FindStringSubmatch(regex *regexp.Regexp) []string

	// Append a new line to the buffer
	Append(s string)

	// ConcatenateLastLine concatenates the string to the last line in the buffer.
	// If the buffer is empty then this is the same as Append(s)
	ConcatenateLastLine(s string)
}

type lineBuffer struct {
	lines   []string
	maxSize int
}

func NewLineBuffer(maxSize int) LineBuffer {
	return &lineBuffer{maxSize: maxSize}
}

func (l *lineBuffer) GetLine(i int) string {
	if i < 0 || i > len(l.lines) {
		return ""
	}
	return l.lines[i]
}

func (l *lineBuffer) GetLines(s, e int) []string {
	if s > e {
		panic(fmt.Errorf("GetLines(%d,%d) start after end", s, e))
	}

	s, e = max(0, s), max(0, e)
	length := len(l.lines) - 1
	s, e = min(s, length), min(e, length)

	var r []string
	for i := s; i <= e; i++ {
		r = append(r, l.lines[i])
	}
	return r
}

func (l *lineBuffer) Clear() {
	l.lines = nil
}

func (l *lineBuffer) MaxSize() int {
	return l.maxSize
}

func (l *lineBuffer) Size() int {
	return len(l.lines)
}

func (l *lineBuffer) CurrentLine() string {
	return l.GetLine(len(l.lines) - 1)
}

func (l *lineBuffer) FindFirst(regex *regexp.Regexp) (int, []string) {
	for i := 0; i < len(l.lines); i++ {
		if match := regex.FindStringSubmatch(strings.Join(l.lines[i:], " ")); match != nil {
			return i, match
		}
	}
	return LineNotFound, nil
}

func (l *lineBuffer) FindLast(regex *regexp.Regexp) (int, []string) {
	for i := len(l.lines) - 1; i > 0; i-- {
		if match := regex.FindStringSubmatch(strings.Join(l.lines[i:], " ")); match != nil {
			return i, match
		}
	}
	return LineNotFound, nil
}

func (l *lineBuffer) Append(s string) {
	l.lines = append(l.lines, s)

	// Keep last LogBufferSize lines in memory
	for len(l.lines) > l.maxSize {
		l.lines = l.lines[1:]
	}
}

func (l *lineBuffer) ConcatenateLastLine(s string) {
	if l.Size() == 0 {
		l.Append(s)
	} else {
		idx := len(l.lines) - 1
		l.lines[idx] = l.lines[idx] + s
	}
}

func (l *lineBuffer) FindStringSubmatch(regex *regexp.Regexp) []string {
	return regex.FindStringSubmatch(l.CurrentLine())
}
