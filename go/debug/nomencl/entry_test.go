package nomencl

import (
	"reflect"
	"testing"
)

func Test_createToc(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want *NomenclEntry
	}{
		{
			name: "Space",
			src:  `\nomenclatureentry{*Space\textvisiblespace@[{\textvisiblespace}]\begingroup A space character\nomeqref {0.0}|nompageref}{i}`,
			want: &NomenclEntry{
				Group: "#",
				Sort:  `*Space`,
				Key:   `\textvisiblespace`,
				Desc:  `A space character`,
			},
		},
		{
			name: "Math",
			src: `\nomenclatureentry{qM$M$@[{$M$}]\begingroup Memory location or register.\\\eg $A$, $X$, $HL$, $OSHWM$\nomeqref {0.0}|nompageref}{i}
`,
			want: &NomenclEntry{
				Group: "Q",
				Sort:  `qM`,
				Key:   `$M$`,
				Desc:  `Memory location or register.\\\eg $A$, $X$, $HL$, $OSHWM$`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := createToc(tt.src); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("createToc() = %v, want %v", got, tt.want)
			}
		})
	}
}
