package state

import (
	"context"
	"fmt"
	"github.com/peter-mount/retep/go/util/task"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// State of processing a single source file
type State struct {
	PackageName string // BaseFileName minus any suffix like .sty .cls etc

	Args     []string    // Copy of command args
	FileName string      // FileName being processed
	FileInfo os.FileInfo // FileInfo of source file

	LineNo          int    // Current line number in source
	RawLine         string // Raw line being parsed
	TrimmedLine     string // RawLine trimmed of leading/trailing whitespace
	ListingDisabled bool   // true then listings are diabled

	data map[string]any

	sectionLevel SectionLevel
}

// NewState create a new State based on a fileName
func NewState(fileName string) *State {
	baseFileName := filepath.Base(fileName)
	state := &State{
		FileName:     fileName,
		PackageName:  strings.TrimSuffix(baseFileName, filepath.Ext(baseFileName)),
		data:         make(map[string]any),
		sectionLevel: sectionLevels[Chapter],
	}
	return state
}

func (w *State) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, stateKey, w)
}

func GetState(ctx context.Context) *State {
	return ctx.Value(stateKey).(*State)
}

func (w *State) SetLine(s string) {
	w.RawLine = s
	w.TrimmedLine = strings.TrimSpace(s)
}

func (w *State) Error(s string) error {
	return fmt.Errorf("%s:%d:%s", w.FileName, w.LineNo, s)
}

func (w *State) Errorf(f string, a ...any) error {
	return w.Error(fmt.Sprintf(f, a...))
}

// GetData a named property. If it does not exist then "" is returned.
func (w *State) GetData(n string) any {
	return w.data[n]
}

// SetData a named property
func (w *State) SetData(n string, v any) {
	w.data[n] = v
}

func (w *State) Remove(n string) {
	delete(w.data, n)
}

// Get a named property. If it does not exist then "" is returned.
func (w *State) Get(n string) string {
	v := w.data[n]
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

// Set a named property
func (w *State) Set(n, v string) {
	w.data[n] = v
}

// IsBool returns true if a property is set to anything other than ""
func (w *State) IsBool(n string) bool {
	_, exists := w.data[n]
	return exists
}

// SetBool sets a key to "true" if v is true, or removes it if false.
func (w *State) SetBool(n string, v bool) {
	if v {
		w.data[n] = "true"
	} else {
		delete(w.data, n)
	}
}

// Enable sets all keys to true
func Enable(keys ...string) func(context.Context) error {
	return stateBool(keys, true)
}

// Disable sets all keys to false
func Disable(keys ...string) func(context.Context) error {
	return stateBool(keys, false)
}

func stateBool(keys []string, v bool) func(context.Context) error {
	return func(ctx context.Context) error {
		s := GetState(ctx)
		for _, key := range keys {
			s.SetBool(key, v)
		}
		return nil
	}
}

// Consume consumes a line
func (w *State) Consume(ctx context.Context) error {
	w.TrimmedLine = ""
	task.SetMatchContext("", ctx)
	return nil
}

func (w *State) FindStringSubmatch(regex *regexp.Regexp) []string {
	match := regex.FindStringSubmatch(w.TrimmedLine)
	// Used for testing
	w.SetData("match", match)
	return match
}
