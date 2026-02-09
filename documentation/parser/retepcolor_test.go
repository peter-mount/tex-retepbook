package parser

import (
	"context"
	"testing"
)

func Test_indexRetepColorDef(t *testing.T) {
	tests := []struct {
		s    []string
		want string
	}{
		{
			s: []string{"", "let", "reteplinkpink"},
			want: `\index{reteplinkpink|indexdefinition}` +
				`\index{retep-color!reteplinkpink|indexdefinition}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.s[0]+"_"+tt.s[1], func(t *testing.T) {
			if got := indexRetepColorDef(context.Background(), tt.s); got != tt.want {
				t.Errorf("retepColorImpl() = %v, want %v", got, tt.want)
			}
		})
	}
}
