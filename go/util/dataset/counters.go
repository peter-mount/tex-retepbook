package dataset

import "github.com/peter-mount/retep/go/util"

type Counter map[string]int

func (c *Counter) init() {
	if *c == nil {
		*c = make(Counter)
	}
}

func (c *Counter) Increment(k string) {
	c.init()
	if v, exist := (*c)[k]; exist {
		(*c)[k] = v + 1
	} else {
		(*c)[k] = 1
	}
}

func (c *Counter) Get(k string) int {
	if *c == nil {
		return 0
	}
	return (*c)[k]
}

func (c *Counter) Size() int {
	return len(*c)
}

func (c *Counter) Keys() []string {
	return util.SortMapKeysInsensitive(*c)
}

func (c *Counter) Set(k string, v int) {
	c.init()
	(*c)[k] = v
}

func (c *Counter) Total() int {
	r := 0
	if *c != nil {
		for _, v := range *c {
			r = r + v
		}
	}
	return r
}

func (c *Counter) ForEach(f func(string, int) error) error {
	if *c == nil {
		return nil
	}
	return util.ForEachMapSortedInsensitiveKey(*c, f)
}

func (c *Counter) DataSet(title string, label ...string) *DataSet[*Counter] {
	return NewDataSet(c, "counter", "counter", title, label...)
}
