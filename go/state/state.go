package state

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

type State struct {
	PackageName string // BaseFileName minus any suffix like .sty .cls etc

	FileName string      // FileName being processed
	FileInfo os.FileInfo // FileInfo of source file

	LineNo          int    // Current line number in source
	RawLine         string // Raw line being parsed
	TrimmedLine     string // RawLine trimmed of leading/trailing whitespace
	ListingDisabled bool   // true then listings are diabled
	KeyPath         string // current key path in pgfkeys

	data map[string]string
}

func NewState(fileName string) *State {
	baseFileName := filepath.Base(fileName)
	state := &State{
		FileName:    fileName,
		PackageName: strings.TrimSuffix(baseFileName, filepath.Ext(baseFileName)),
		data:        make(map[string]string),
	}
	return state
}

func (w *State) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "State", w)
}

func GetState(ctx context.Context) *State {
	return ctx.Value("State").(*State)
}

func (w *State) Get(n string) string {
	return w.data[n]
}

func (w *State) Set(n, v string) {
	w.data[n] = v
}

func (w *State) IsBool(n string) bool {
	return w.data[n] == "true"
}

func (w *State) SetBool(n string, v bool) {
	if v {
		w.data[n] = "true"
	} else {
		w.data[n] = "false"
	}
}

func Enable(keys ...string) func(context.Context) error {
	return stateBool(keys, true)
}

func Disable(keys ...string) func(context.Context) error {
	return stateBool(keys, false)
}

func stateBool(keys []string, v bool) func(context.Context) error {
	return func(ctx context.Context) error {
		for _, key := range keys {
			GetState(ctx).SetBool(key, v)
		}
		return nil
	}
}

func (w *State) Consume() error {
	w.TrimmedLine = ""
	return nil //task.StopTask
}
