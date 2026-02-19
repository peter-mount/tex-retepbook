package util

import (
	"sort"
	"strings"
)

type Counter map[string]int

func (c Counter) Increment(k string) {
	if v, exist := c[k]; exist {
		c[k] = v + 1
	} else {
		c[k] = 1
	}
}

func (c Counter) Get(k string) int {
	return c[k]
}

func (c Counter) Size() int {
	return len(c)
}

func (c Counter) Keys() []string {
	var l []string
	for k, _ := range c {
		l = append(l, k)
	}

	sort.SliceStable(l, func(i, j int) bool {
		return strings.ToLower(l[i]) < strings.ToLower(l[j])
	})
	return l
}

func (c Counter) ForEach(f func(string, int) error) error {
	for _, k := range c.Keys() {
		if err := f(k, c[k]); err != nil {
			return err
		}
	}
	return nil
}
