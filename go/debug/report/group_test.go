package report

import (
	"github.com/peter-mount/retep/go/util"
	"github.com/peter-mount/retep/go/util/dataset"
	"slices"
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
			name: "DataSet",
			args: dataset.NewDataSet([]string{}, "template", "class", "title", "header"),
			want: "title",
		},
		{
			name: "DataSet",
			args: dataset.NewDataSet([]int{}, "template", "class", "list of integers", "header"),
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

func TestCaseInsensitiveSort(t *testing.T) {
	tests := []struct {
		name string
		src  []string
		want []string
	}{
		{
			name: "toc",
			src:  []string{"List of Figures", "List of Tables", "Table of Contents", "List of Listings"},
			want: []string{"List of Figures", "List of Listings", "List of Tables", "Table of Contents"},
		},
		{
			name: "index",
			src:  []string{"macros", "Main Index", "packages", "colours", "environments", "pgfkeys", "values"},
			want: []string{"colours", "environments", "macros", "Main Index", "packages", "pgfkeys", "values"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := util.SortEntries(tt.src, CaseInsensitiveSort)
			if !slices.Equal(got, tt.want) {
				t.Errorf("CaseInsensitiveSort() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPrefixedSorter(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
		src    []string
		want   []string
	}{
		{
			name:   "toc",
			prefix: "Table of Contents",
			src:    []string{"List of Figures", "List of Tables", "Table of Contents", "List of Listings"},
			want:   []string{"Table of Contents", "List of Figures", "List of Listings", "List of Tables"},
		},
		{
			name:   "index",
			prefix: "Main Index",
			src:    []string{"macros", "Main Index", "packages", "colours", "environments", "pgfkeys", "values"},
			want:   []string{"Main Index", "colours", "environments", "macros", "packages", "pgfkeys", "values"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := util.SortEntries(tt.src, PrefixedSorter(tt.prefix))
			if !slices.Equal(got, tt.want) {
				t.Errorf("PrefixedSorter() = %v, want %v", got, tt.want)
			}
		})
	}
}
