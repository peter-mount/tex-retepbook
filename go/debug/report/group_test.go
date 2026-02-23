package report

import (
	"github.com/peter-mount/retep/go/util"
	"testing"
)

type testStruct struct{ title string }

func (t *testStruct) Title() string { return t.title }

func Test_getTitle(t *testing.T) {

	tests := []struct {
		name string
		args any
		want string
	}{
		{
			name: "Dataset",
			args: util.NewDataSet([]string{}, "template", "class", "title", "header"),
			want: "title",
		},
		{
			name: "Dataset",
			args: util.NewDataSet([]int{}, "template", "class", "list of integers", "header"),
			want: "list of integers",
		},
		{
			name: "method",
			args: &testStruct{title: "title from method"},
			want: "title from method",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getTitle(tt.args); got != tt.want {
				t.Errorf("getTitle() = %v, want %v", got, tt.want)
			}
		})
	}
}
