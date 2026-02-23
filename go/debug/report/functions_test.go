package report

import (
	"testing"
)

func Test_isFile(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{
			name: "documentation/retep.aux",
			want: false,
		},
		{
			name: "documentation/retep.aux:3870",
			want: false,
		},
		{
			name: "./documentation/retep-common/table.tex",
			want: true,
		},
		{
			name: "./documentation/retep-common/table.tex:6",
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isFile(tt.name); got != tt.want {
				t.Errorf("isFile() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_linkFile(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "documentation/retep.aux",
			want: "documentation/retep.aux",
		},
		{
			name: "documentation/retep.aux:3870",
			want: "documentation/retep.aux:3870",
		},
		{
			name: "./documentation/retep-common/table.tex",
			want: `<a href="#JXGlEq89Q">./documentation/retep-common/table.tex</a>`,
		},
		{
			name: "./documentation/retep-common/table.tex:6",
			want: `<a href="#JXGlEq89Q">./documentation/retep-common/table.tex</a>:6`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := linkFile(tt.name); string(got) != tt.want {
				t.Errorf("linkFile() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_linkFileLine(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{
			name: "documentation/retep.aux",
			want: "documentation/retep.aux",
		},
		{
			name: "documentation/retep.aux:3870",
			want: "documentation/retep.aux:3870",
		},
		{
			name: "./documentation/retep-common/table.tex",
			want: "./documentation/retep-common/table.tex",
		},
		{
			name: "./documentation/retep-common/table.tex:6",
			want: `<a href="#JXGlEq89Q">./documentation/retep-common/table.tex</a>:6`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := linkFileLine(tt.name); string(got) != tt.want {
				t.Errorf("linkFile() = %v, want %v", got, tt.want)
			}
		})
	}
}
