package util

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
	return SortMapKeysInsensitive(c)
}

func (c Counter) Set(k string, v int) {
	c[k] = v
}

func (c Counter) Total() int {
	r := 0
	for _, v := range c {
		r = r + v
	}
	return r
}

func (c Counter) ForEach(f func(string, int) error) error {
	return ForEachMapSortedInsensitiveKey(c, f)
}
