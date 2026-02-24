package util

import (
	"testing"
)

type sizeStructP struct {
	val int
}

func (s *sizeStructP) Size() int {
	return 42
}

type sizeStructNP struct {
	val int
}

func (s sizeStructNP) Size() int {
	return 42
}

func TestSize(t *testing.T) {
	tests := []struct {
		name  string
		data  func() any
		want  int
		panic string
	}{
		{
			name: "slice",
			data: func() any { return []string{"a", "b", "C"} },
			want: 3,
		},
		// structP has Size() on a pointer
		{
			name: "struct P Val",
			data: func() any { return sizeStructP{} },
			// This should panic as we cannot access * bound functions from a non-pointer struct
			panic: "cannot Size() type util.sizeStructP",
		},
		{
			name: "struct P Ref",
			data: func() any { return &sizeStructP{} },
			want: 42,
		},
		// structP has Size() on a non-pointer
		{
			name: "struct NP Val",
			data: func() any { return sizeStructNP{} },
			want: 42,
		},
		{
			name: "struct NP Ref",
			data: func() any { return &sizeStructNP{} },
			want: 42,
		},
		// SequentialMapPtr on both pass by value and reference
		{
			name: "SequentialMap Val",
			data: func() any {
				var v SequentialMap[string, int]
				v.Put("a", 1)
				return v
			},
			// This should panic as we cannot access * bound functions from a non-pointer struct
			panic: "cannot Size() type util.SequentialMap[string,int]",
		},
		{
			name: "SequentialMap Ref",
			data: func() any {
				var v SequentialMap[string, int]
				v.Put("a", 1)
				return &v
			},
			want: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				a := recover()
				if err, ok := a.(error); ok {
					got := err.Error()
					if tt.panic == "" {
						t.Errorf("Got unexpected panic %q", got)
					} else if got != tt.panic {
						t.Errorf("Got panic %q, expected %q", got, tt.panic)
					}
				} else if a != nil {
					t.Errorf("Got unexpected panic %v", a)
				}
			}()

			if got := Size(tt.data()); got != tt.want {
				t.Errorf("size() = %v, want %v", got, tt.want)
			}
		})
	}
}
