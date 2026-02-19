package util

import (
	"fmt"
	"strconv"
	"testing"
)

func TestExpandTabs(t *testing.T) {
	tests := []struct {
		string string
		want   string
	}{
		{
			string: "\tnew = {cornflower}{",
			want:   "    new = {cornflower}{",
		},
		{
			string: ".\tnew = {cornflower}{",
			want:   ".   new = {cornflower}{",
		},
		{
			string: "..\tnew = {cornflower}{",
			want:   "..  new = {cornflower}{",
		},
		{
			string: "...\tnew = {cornflower}{",
			want:   "... new = {cornflower}{",
		},
		{
			string: "....\tnew = {cornflower}{",
			want:   "....    new = {cornflower}{",
		},
	}
	for ti, tt := range tests {
		t.Run(strconv.Itoa(ti), func(t *testing.T) {
			if got := ExpandTabs(tt.string, 4); got != tt.want {
				t.Errorf("ExpandTabs() = %q, want %q", got, tt.want)
			}
		})
	}
}

func Test_TexEscape(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    `\begin{theindex}`,
			want: `\textbackslash begin\{theindex\}`,
		},
		{
			s:    `\begin\{theindex\}`,
			want: `\textbackslash begin\{theindex\}`,
		},
		{
			// This should keep the \\ as-is
			s:    `see also={hello\\world}`,
			want: `see also=\{hello\\world\}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.s, func(t *testing.T) {
			if got := TexEscape(tt.s); got != tt.want {
				fmt.Println(got)
				t.Errorf("Replace() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLabelKey(t *testing.T) {
	tests := []struct {
		reference string
		want      string
	}{
		// TODO: Add test cases.
		// Test \retepIdxItem and \@retepIdxItem differ
		{
			reference: `\retepIdxItem`,
			want:      `src:macro:def:retepIdxItem`,
		},
		{
			reference: `\@retepIdxItem`,
			want:      `src:macro:def:@retepIdxItem`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.reference, func(t *testing.T) {
			if got := LabelKey("src:macro:def:", tt.reference); got != tt.want {
				t.Errorf("LabelKey() = %v, want %v", got, tt.want)
			}
		})
	}
}
