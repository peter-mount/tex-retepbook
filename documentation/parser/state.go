package parser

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
	Listings        ListingMode
}

type ListingMode uint8

const (
	// ListingMode include listings as normal
	ListingNormal ListingMode = iota
	// ListingIgnore do not output listings
	ListingIgnore
)

func NewState(fileName string) *State {
	baseFileName := filepath.Base(fileName)
	state := &State{
		FileName:    fileName,
		PackageName: strings.TrimSuffix(baseFileName, filepath.Ext(baseFileName)),
	}
	return state
}

func (w *State) WithKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, "State", w)
}

func GetState(ctx context.Context) *State {
	return ctx.Value("State").(*State)
}

func ListingModeCmd(ctx context.Context) error {
	state := GetState(ctx)
	wasDisabled := state.ListingDisabled
	nowDisabled := strings.HasPrefix(state.TrimmedLine, "%%STOP")

	switch {
	// Going from enabled to disabled then we need to write the listing so far
	case !wasDisabled && nowDisabled:
		GetDocument(ctx).endListing()
	// Going from disabled to enabled then we need to skip the existing lines
	case wasDisabled && !nowDisabled:
		GetDocument(ctx).skipListing()
	}

	// Now set the new state
	state.ListingDisabled = nowDisabled

	return nil
}
