package idxfile

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func Test_newIndexEntry(t *testing.T) {
	tests := []struct {
		name string
		line string
		want *Entry
	}{
		{
			name: "Plain item with page number",
			line: `\indexentry[retep]{postit|hyperpage}{34}`,
			want: &Entry{
				Name: "retep",
				Spec: "postit|hyperpage",
				Page: "34",
			},
		},
		{
			name: "item with reference",
			line: `\indexentry[retep]{wide layout|hyperxindexformat{\indexdefinition}}{27}`,
			want: &Entry{
				Name: "retep",
				Spec: "wide layout|hyperxindexformat{\\indexdefinition}",
				Page: "27",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newIndexEntry(tt.line)

			switch {
			case got == nil:
				t.Error("No Entry returned")

			case !reflect.DeepEqual(got, tt.want):
				t.Errorf("newIndexEntry() = %v, want %v", got, tt.want)
			}

			// If we failed add detail to output to help debugging it
			if t.Failed() {
				fmt.Printf("Test failed:%s\n", tt.line)
			}
		})
	}
}

func TestEntry_Encode(t *testing.T) {
	tests := []struct {
		name  string
		entry *Entry
		want  *IndexRow
	}{
		{
			name:  "Plain item with page number",
			entry: &Entry{Page: "34", Spec: `postit|hyperpage`},
			want: &IndexRow{
				Seq:   "P",
				Group: "P",
				Row:   []string{"postit", "", "", "34", ""},
				Class: []string{"", "", "", "", ""},
			},
		},
		{
			name:  "item with reference",
			entry: &Entry{Page: "27", Spec: `wide layout|hyperxindexformat{\indexdefinition}`},
			want: &IndexRow{
				Seq:   "W",
				Group: "W",
				Row:   []string{"wide layout", "", "", "27", "indexdefinition"},
				Class: []string{"", "", "", "", ""},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.entry.Encode()

			switch {
			case got == nil:
				t.Error("No Entry returned")

			case !reflect.DeepEqual(got, tt.want):
				t.Errorf("Encode() = %s:%q \"%s\" want %s:%q \"%s\"",
					got.Seq, got.Group, strings.Join(got.Row, `","`),
					tt.want.Seq, tt.want.Group, strings.Join(tt.want.Row, `","`))
			}
		})
	}
}
