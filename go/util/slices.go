package util

import (
	"slices"
	"sort"
	"strings"
)

// AppendIfNotPresent appends v to s if s does not contain v
func AppendIfNotPresent[S ~[]E, E comparable](s S, v E) S {
	if !slices.Contains(s, v) {
		return append(s, v)
	}
	return s
}

// ForEachEntry calls a function for every entry within a slice
func ForEachEntry[S ~[]E, E any](s S, f func(E) error) error {
	for _, v := range s {
		if err := f(v); err != nil {
			return err
		}
	}
	return nil
}

// MapKeys returns a slice of every key in a map
func MapKeys[S ~map[K]V, K comparable, V any](s S) []K {
	var r []K
	for k, _ := range s {
		r = append(r, k)
	}
	return r
}

// MapValues returns a slice of every value in a map
func MapValues[S ~map[K]V, K comparable, V any](s S) []V {
	var r []V
	for _, v := range s {
		r = append(r, v)
	}
	return r
}

// SortMapKeys returns a slice of the keys of a map which are case-sensitively sorted.
func SortMapKeys[S ~map[string]V, V any](s S) []string {
	return sortMapKeys(s, func(s string) string { return s })
}

// SortMapKeysInsensitive returns a slice of the keys of a map which are case-insensitively sorted.
func SortMapKeysInsensitive[S ~map[string]V, V any](s S) []string {
	return sortMapKeys(s, strings.ToLower)
}

func sortMapKeys[S ~map[string]V, V any](s S, f func(string) string) []string {
	var l []string
	for k, _ := range s {
		l = append(l, k)
	}

	sort.SliceStable(l, func(i, j int) bool {
		return f(l[i]) < f(l[j])
	})
	return l
}

// ForEachMapKey run f against each key,value in a map. The order of the keys are the natural order of the map
func ForEachMapKey[S ~map[K]V, K comparable, V any](s S, f func(K, V) error) error {
	for k, v := range s {
		if err := f(k, v); err != nil {
			return err
		}
	}
	return nil
}

// ForEachMapSortedKey run f against each key,value in a map. keys are sorted case-sensitively before hand
func ForEachMapSortedKey[S ~map[string]V, V any](s S, f func(string, V) error) error {
	return forEachMapKey(s, f, func(s S) []string {
		return SortMapKeys(s)
	})
}

// ForEachMapSortedInsensitiveKey run f against each key,value in a map. keys are sorted case-insensitively before hand
func ForEachMapSortedInsensitiveKey[S ~map[string]V, V any](s S, f func(string, V) error) error {
	return forEachMapKey(s, f, func(s S) []string {
		return SortMapKeysInsensitive(s)
	})
}

func forEachMapKey[S ~map[string]V, V any](s S, f func(string, V) error, keys func(S) []string) error {
	for _, k := range SortMapKeys(s) {
		if err := f(k, s[k]); err != nil {
			return err
		}
	}
	return nil
}

type Stack[V any] []V

// Push a value onto the stack
func (s *Stack[V]) Push(v V) {
	*s = append(*s, v)
}

// Pop a value from the stack
func (s *Stack[V]) Pop() V {
	l := len(*s) - 1
	if l < 0 {
		panic("Stack Empty")
	}
	v := (*s)[l]
	*s = (*s)[:l]
	return v
}

// Peek looks at the last entry on the stack but does not remove it
func (s *Stack[V]) Peek() V {
	l := len(*s) - 1
	if l < 0 {
		panic("Stack Empty")
	}
	return (*s)[l]
}

// Size of the stack
func (s *Stack[V]) Size() int {
	return len(*s)
}

// IsEmpty true if the stack is empty
func (s *Stack[V]) IsEmpty() bool {
	return len(*s) == 0
}
