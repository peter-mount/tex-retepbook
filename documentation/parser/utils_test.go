package parser

import (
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
