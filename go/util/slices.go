package util

import (
	"iter"
	"reflect"
	"slices"
	"sort"
	"strings"
)

// IsNil returns true if the argument is nil.
func IsNil(v any) bool {
	vt := reflect.ValueOf(v)
	switch vt.Kind() {
	// For these always return false otherwise we cannot insert 0 etc
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64,
		reflect.Complex64, reflect.Complex128,
		reflect.Bool:
		return false

	default:
		return !vt.IsValid() || vt.IsZero()
	}
}

func SortSliceInsensitive(l [][]string, s, e int) func(i, j int) bool {
	return func(i, j int) bool {
		return SortStringsInsensitive(l[i], l[j], s, e)
	}
}

// SortStringsInsensitive returns true if string slice a is lexically before slice b between elements s and e.
// s is the starting index, e is the index after the range to be matched.
func SortStringsInsensitive(a, b []string, s, e int) bool {
	al, bl := len(a), len(b)
	for ei := s; ei < e; ei++ {
		if al < ei {
			return false
		}
		if bl < ei {
			return true
		}

		as, bs := strings.ToLower(a[ei]), strings.ToLower(b[ei])
		switch {
		case as < bs:
			return true
		case as > bs:
			return false
		}
	}
	return false
}

// SortableInt takes a string containing an arabic number and returns a string with it containing 6 digits.
// This allows a numeric string to be sorted in numerical order without having to convert between string,int and string again.
// Also, "" encodes as 0 by default.
func SortableInt(s string) string {
	s = "000000" + s
	return s[len(s)-6:]
}

// AppendIfNotPresent appends v to s if s does not contain v
func AppendIfNotPresent[S ~[]E, E comparable](s S, v E) S {
	if !Contains(s, v) {
		return append(s, v)
	}
	return s
}

func Contains[S ~[]E, E comparable](s S, e E) bool {
	for _, x := range s {
		if x == e {
			return true
		}
	}
	return false
}

// SortEntries returns a new slice with the elements sorted by a function which accepts two elements.
func SortEntries[S ~[]E, E any](s S, f func(E, E) bool) []E {
	var l []E
	for _, e := range s {
		l = append(l, e)
	}
	return sortEntries(l, f)
}

func sortEntries[S ~[]E, E any](s S, f func(E, E) bool) []E {
	sort.SliceStable(s, func(i, j int) bool {
		return f(s[i], s[j])
	})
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

// ForEachMapSortedKey run f against each key,value in a map. keys are sorted case-sensitively beforehand
func ForEachMapSortedKey[S ~map[string]V, V any](s S, f func(string, V) error) error {
	return forEachMapKey(s, f, func(s S) []string {
		return SortMapKeys(s)
	})
}

// ForEachMapSortedInsensitiveKey run f against each key,value in a map. keys are sorted case-insensitively beforehand
func ForEachMapSortedInsensitiveKey[S ~map[string]V, V any](s S, f func(string, V) error) error {
	return forEachMapKey(s, f, func(s S) []string {
		return SortMapKeysInsensitive(s)
	})
}

func forEachMapKey[S ~map[string]V, V any](s S, f func(string, V) error, keys func(S) []string) error {
	for _, k := range keys(s) {
		if err := f(k, s[k]); err != nil {
			return err
		}
	}
	return nil
}

// Factory which creates a value based on it's key
type Factory[K comparable, V any] func(K) V

type Replacer[K comparable, V any] func(K, V) V

type KeyValue[K comparable, V any] struct {
	Key   K
	Value V
}

type MultiKey struct {
	Key   List[string]
	Value List[string]
}

func (e *MultiKey) Values() [][]string {
	var r [][]string

	for (len(e.Key) + len(e.Value)) > 0 {
		r = append(r, []string{e.Key.RemoveFirst(), e.Value.RemoveFirst()})
	}

	return r
}

// Map of key value pairs.
type Map[K comparable, V any] map[K]V

func (m *Map[K, V]) init() {
	if *m == nil {
		*m = make(Map[K, V])
	}
}

// Get returns the named value or nil of not present
func (m *Map[K, V]) Get(k K) V {
	v, _ := m.get(k)
	return v
}

// ContainsKey returns true if the key exists
func (m *Map[K, V]) ContainsKey(k K) bool {
	_, exists := m.get(k)
	return exists
}

func (m *Map[K, V]) get(k K) (V, bool) {
	// Return nil or zero depending on type of V
	if m == nil {
		var r V
		return r, false
	}

	v, exists := (*m)[k]
	return v, exists
}

// IsEmpty returns true if the map is empty
func (m *Map[K, V]) IsEmpty() bool {
	return len(*m) == 0
}

func (m *Map[K, V]) Size() int {
	if m == nil {
		return 0
	}
	return len(*m)
}

// Put a new value into the map. Any existing entry is replaced.
// This does nothing if either key for value is nil.
// The returned value is the original value or nil if not present.
func (m *Map[K, V]) Put(k K, v V) V {
	var old V
	if !IsNil(k) && !IsNil(v) {
		m.init()
		old = (*m)[k]
		(*m)[k] = v
	}
	return old
}

// PutIfAbsent puts a value into the map only if it does not exist.
//
// When the key does not exist then the factory function is used to create the entry.
//
// This does nothing if k is nil or the factory returns nil.
//
// The value returned is the key now present.
//
// If nil is returned then the key did not exist and the factory returned nil.
func (m *Map[K, V]) PutIfAbsent(k K, f Factory[K, V]) V {
	v, exists := m.get(k)
	if !exists {
		v = f(k)
		m.Put(k, v)
	}
	return v
}

// PutAll puts every key in Map b into this map.
// The function is called for each key,value pair and returns the key and value to insert.
//
// If the function is nil, then all keys are copied verbatim.
//
// If the key or value returned by the function is nil then that key,value pair is not copied - e.g. it's been filtered.
//
// If the function returns an error the copy is aborted leaving this map with a partial copy of the values.
func (m *Map[K, V]) PutAll(b Map[K, V], f func(k K, v V) (K, V, error)) error {
	return b.ForEach(func(k K, v V) (err error) {
		if f != nil {
			k, v, err = f(k, v)
		}
		if err == nil {
			m.Put(k, v)
		}

		return
	})
}

// Remove the named key, returning the value removed or nil if it didn't exist.
func (m *Map[K, V]) Remove(k K) V {
	old, exists := m.get(k)
	if exists {
		delete(*m, k)
	}
	return old
}

// Replace will call a function for the given key.
//
// The value passed to the function is the current value or nil if there is none.
//
// The value returned from the function will be placed in the map if it is not nil.
//
// If the value returned from the function is nil then the existing value of the key is removed.
func (m *Map[K, V]) Replace(k K, f Replacer[K, V]) V {
	v := f(k, m.Get(k))
	if IsNil(v) {
		m.Remove(k)
	} else {
		m.Put(k, v)
	}
	return v
}

// Clear removes all keys from the map
func (m *Map[K, V]) Clear() {
	if m != nil {
		// Get a copy of the keys first, so we can safely delete them
		var keys []K
		for k, _ := range *m {
			keys = append(keys, k)
		}
		for _, k := range keys {
			m.Remove(k)
		}
	}
}

// Keys returns a slice of the keys in the map.
func (m *Map[K, V]) Keys() []K {
	var l []K
	if m != nil {
		for k, _ := range *m {
			l = append(l, k)
		}
	}
	return l
}

// SortedKeys returns a slice of keys sorted by a function.
// The function should return true if the first key precedes the second
func (m *Map[K, V]) SortedKeys(f func(K, K) bool) []K {
	return sortEntries(m.Keys(), f)
}

// ForEach calls a function for each key,value pair
func (m *Map[K, V]) ForEach(f func(K, V) error) error {
	if m == nil {
		return nil
	}
	return ForEachMapKey(*m, f)
}

// Values returns a slice of KeyValue's in natural order for the underlying map
func (m *Map[K, V]) Values() []KeyValue[K, V] {
	var r []KeyValue[K, V]
	if m != nil {
		for k, v := range *m {
			r = append(r, KeyValue[K, V]{k, v})
		}
	}
	return r
}

// StringMap a map keyed with string
type StringMap[V any] map[string]V

func (m *StringMap[V]) init() {
	if *m == nil {
		*m = make(StringMap[V])
	}
}

// Get returns the named value or nil of not present
func (m *StringMap[V]) Get(k string) V {
	v, _ := m.get(k)
	return v
}

// ContainsKey returns true if the key exists
func (m *StringMap[V]) ContainsKey(k string) bool {
	_, exists := m.get(k)
	return exists
}

func (m *StringMap[V]) get(k string) (V, bool) {
	// Return nil or zero depending on type of V
	if m == nil {
		var r V
		return r, false
	}

	v, exists := (*m)[k]
	return v, exists
}

// IsEmpty returns true if the map is empty
func (m *StringMap[V]) IsEmpty() bool {
	return len(*m) == 0
}

func (m *StringMap[V]) Size() int {
	if m == nil {
		return 0
	}
	return len(*m)
}

// Put a new value into the map. Any existing entry is replaced.
// This does nothing if either key is "" or the value is nil
// The returned value is the original value or nil if not present.
func (m *StringMap[V]) Put(k string, v V) V {
	var old V
	if k != "" && !IsNil(v) {
		m.init()
		old = (*m)[k]
		(*m)[k] = v
	}
	return old
}

// PutIfAbsent puts a value into the map only if it does not exist.
//
// When the key does not exist then the factory function is used to create the entry.
//
// This does nothing if k is "" or the factory returns nil.
//
// The value returned is the key now present.
//
// If nil is returned then the key did not exist and the factory returned nil.
func (m *StringMap[V]) PutIfAbsent(k string, f Factory[string, V]) V {
	v, exists := m.get(k)
	if !exists {
		v = f(k)
		m.Put(k, v)
	}
	return v
}

// PutAll puts every key in Map b into this map.
// The function is called for each key,value pair and returns the key and value to insert.
//
// If the function is nil, then all keys are copied verbatim.
//
// If the key is "" or the value returned by the function is nil then that key,value pair is not copied - e.g. it's been filtered.
//
// If the function returns an error the copy is aborted leaving this map with a partial copy of the values.
func (m *StringMap[V]) PutAll(b StringMap[V], f func(k string, v V) (string, V, error)) error {
	return b.ForEach(func(k string, v V) (err error) {
		if f != nil {
			k, v, err = f(k, v)
		}

		if err == nil {
			m.Put(k, v)
		}

		return
	})
}

// Remove the named key, returning the value removed or nil if it didn't exist.
func (m *StringMap[V]) Remove(k string) V {
	old, exists := m.get(k)
	if exists {
		delete(*m, k)
	}
	return old
}

// Replace will call a function for the given key.
//
// The value passed to the function is the current value or nil if there is none.
//
// The value returned from the function will be placed in the map if it is not nil.
//
// If the value returned from the function is nil then the existing value of the key is removed.
func (m *StringMap[V]) Replace(k string, f Replacer[string, V]) V {
	v := f(k, m.Get(k))
	if IsNil(v) {
		m.Remove(k)
	} else {
		m.Put(k, v)
	}
	return v
}

// Clear removes all keys from the map
func (m *StringMap[V]) Clear() {
	if m != nil {
		// Get a copy of the keys first, so we can safely delete them
		var keys []string
		for k, _ := range *m {
			keys = append(keys, k)
		}
		for _, k := range keys {
			m.Remove(k)
		}
	}
}

// ForEach calls a function for each key,value pair
func (m *StringMap[V]) ForEach(f func(string, V) error) error {
	if m == nil {
		return nil
	}
	return ForEachMapKey(*m, f)
}

// ForEachSortedKey calls a function for each key,value pair. The order will be the keys sorted case-sensitively.
func (m *StringMap[V]) ForEachSortedKey(f func(string, V) error) error {
	if m == nil {
		return nil
	}
	return ForEachMapSortedKey(*m, f)
}

// ForEachSortedInsensitiveKey calls a function for each key,value pair. The order will be the keys sorted case-insensitively.
func (m *StringMap[V]) ForEachSortedInsensitiveKey(f func(string, V) error) error {
	if m == nil {
		return nil
	}
	return ForEachMapSortedInsensitiveKey(*m, f)
}

// Keys returns a slice of the keys in the map.
func (m *StringMap[V]) Keys() []string {
	var l []string
	if m != nil {
		for k, _ := range *m {
			l = append(l, k)
		}
	}
	return l
}

func (m *StringMap[V]) OrderedKeys() []string {
	return SortEntries(
		m.Keys(),
		func(a, b string) bool {
			return strings.ToLower(a) < strings.ToLower(b)
		})
}

// SortedKeys returns a slice of keys sorted by a function.
// The function should return true if the first string precedes the second
func (m *StringMap[V]) SortedKeys(f func(string, string) bool) []string {
	return sortEntries(m.Keys(), f)
}

// ForEachSliceStable like ForEachSortedInsensitiveKey except the key is passed to a function to translate it first.
func (m *StringMap[V]) ForEachSliceStable(t func(a, b string) bool, f func(string, V) error) error {
	if m == nil {
		return nil
	}
	return forEachMapKey(*m, f, func(_ StringMap[V]) []string {
		return m.SortedKeys(t)
	})
}

// Values returns a slice of KeyValue's in natural order for the underlying map
func (m *StringMap[V]) Values() []KeyValue[string, V] {
	var r []KeyValue[string, V]
	if m != nil {
		_ = m.ForEachSortedInsensitiveKey(func(k string, v V) error {
			r = append(r, KeyValue[string, V]{k, v})
			return nil
		})
	}
	return r
}

// SequentialMap of key value pairs.
type SequentialMap[K comparable, V any] struct {
	m map[K]V // Underlying map
	s List[K] // Keys in sequence inserted
}

func (m *SequentialMap[K, V]) getMap() map[K]V {
	if m.m == nil {
		m.m = make(map[K]V)
	}
	return m.m
}

// Get returns the named value or nil of not present
func (m *SequentialMap[K, V]) Get(k K) V {
	v, _ := m.get(k)
	return v
}

// ContainsKey returns true if the key exists
func (m *SequentialMap[K, V]) ContainsKey(k K) bool {
	_, exists := m.get(k)
	return exists
}

func (m *SequentialMap[K, V]) get(k K) (V, bool) {
	v, e := m.getMap()[k]
	return v, e
}

// IsEmpty returns true if the map is empty
func (m *SequentialMap[K, V]) IsEmpty() bool {
	return m.m == nil || len(m.m) == 0
}

func (m *SequentialMap[K, V]) Size() int {
	if m.m == nil {
		return 0
	}
	return len(m.m)
}

// Keys returns a slice of the keys in the map.
func (m *SequentialMap[K, V]) Keys() []K {
	return m.s.Slice()
}

// Put a new value into the map. Any existing entry is replaced.
// This does nothing if either key for value is nil
// The returned value is the original value or nil if not present.
func (m *SequentialMap[K, V]) Put(k K, v V) V {
	var old V

	if !IsNil(k) && !IsNil(v) {
		var exists bool
		old, exists = m.get(k)
		if !exists {
			m.s.AddIfNotPresent(k)
		}

		m.m[k] = v
	}

	return old
}

// PutIfAbsent puts a value into the map only if it does not exist.
//
// When the key does not exist then the factory function is used to create the entry.
//
// This does nothing if k is nil or the factory returns nil.
//
// The value returned is the key now present.
//
// If nil is returned then the key did not exist and the factory returned nil.
func (m *SequentialMap[K, V]) PutIfAbsent(k K, f Factory[K, V]) V {
	v, exists := m.get(k)
	if !exists {
		v = f(k)
		m.Put(k, v)
	}
	return v
}

// PutAll puts every key in Map b into this map.
// The function is called for each key,value pair and returns the key and value to insert.
//
// If the function is nil, then all keys are copied verbatim.
//
// If the key or value returned by the function is nil then that key,value pair is not copied - e.g. it's been filtered.
//
// If the function returns an error the copy is aborted leaving this map with a partial copy of the values.
func (m *SequentialMap[K, V]) PutAll(b Map[K, V], f func(k K, v V) (K, V, error)) error {
	return b.ForEach(func(k K, v V) (err error) {
		if f != nil {
			k, v, err = f(k, v)
		}
		if err == nil {
			m.Put(k, v)
		}
		return
	})
}

// Remove the named key, returning the value removed or nil if it didn't exist.
func (m *SequentialMap[K, V]) Remove(k K) V {
	old, exists := m.getMap()[k]
	if exists {
		delete(m.m, k)
		m.s.Remove(k)
	}
	return old
}

// Replace will call a function for the given key.
//
// The value passed to the function is the current value or nil if there is none.
//
// The value returned from the function will be placed in the map if it is not nil.
//
// If the value returned from the function is nil then the existing value of the key is removed.
func (m *SequentialMap[K, V]) Replace(k K, f Replacer[K, V]) V {
	v := f(k, m.Get(k))
	if IsNil(v) {
		m.Remove(k)
	} else {
		m.Put(k, v)
	}
	return v
}

// Clear removes all keys from the map
func (m *SequentialMap[K, V]) Clear() {
	if m.IsEmpty() {
		return
	}

	// Get a copy of the keys first, so we can safely delete them
	var keys []K
	for k, _ := range m.m {
		keys = append(keys, k)
	}
	for _, k := range keys {
		m.Remove(k)
	}
}

// ForEach calls a function for each key,value pair. The order is that of when the keys were first inserted into the map.
func (m *SequentialMap[K, V]) ForEach(f func(K, V) error) error {
	if m.IsEmpty() {
		return nil
	}

	return m.s.ForEach(func(k K) error {
		if v, exists := m.m[k]; exists {
			return f(k, v)
		}
		return nil
	})
}

// Values returns a slice of KeyValue's in natural order for the underlying map
func (m *SequentialMap[K, V]) Values() []KeyValue[K, V] {
	var r []KeyValue[K, V]
	if !m.IsEmpty() {
		for k, v := range m.m {
			r = append(r, KeyValue[K, V]{k, v})
		}
	}
	return r
}

// Stack implements a FIFO stack
type Stack[V comparable] []V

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

// Drain returns an iterator which will drain every entry
func (s *Stack[V]) Drain() iter.Seq[V] {
	return func(yield func(V) bool) {
		for !s.IsEmpty() {
			v := s.Pop()
			if !IsNil(v) && !yield(v) {
				break
			}
		}
		// Ensure we are drained, in case the seq didn't yield
		*s = nil
	}
}

// Size of the stack
func (s *Stack[V]) Size() int {
	return len(*s)
}

// IsEmpty true if the stack is empty
func (s *Stack[V]) IsEmpty() bool {
	return len(*s) == 0
}

// ForEach calls a function for each entry in the stack from the most recent to oldest elements.
// The function called will be passed the position of the element and the element.
// 0 is the most recent, 1 the next entry and so on.
func (s *Stack[V]) ForEach(f func(int, V) error) error {
	if !s.IsEmpty() {
		idx := 0
		// Note: the most recent is the last element so traverse backwards
		for i := len(*s) - 1; i >= 0; i-- {
			if err := f(idx, (*s)[i]); err != nil {
				return err
			}
			idx++
		}
	}
	return nil
}

// Find will return the first element in the stack that a predicate returns true for
func (s *Stack[V]) Find(f func(V) bool) V {
	var result V
	if !s.IsEmpty() {
		found := false
		// Note: the most recent is the last element so traverse backwards
		for i := len(*s) - 1; i >= 0 && !found; i-- {
			found = f((*s)[i])
		}
	}
	return result
}

// AddToList adds the stack contents to the specified List.
// This will order them with the most recent/top entry first then goes down the stack
func (s *Stack[V]) AddToList(l *List[V]) {
	_ = s.ForEach(func(_ int, v V) error {
		l.Add(v)
		return nil
	})
}

// List is a slice of elements
type List[E comparable] []E

// Add an entry to the end of the List
// If v is nill this does nothing
func (l *List[E]) Add(v E) {
	if !IsNil(v) {
		*l = append(*l, v)
	}
}

// AddIfNotPresent adds an entry to the end of the List if the entry is not in the list
func (l *List[E]) AddIfNotPresent(e E) {
	if !IsNil(e) && !l.Contains(e) {
		l.Add(e)
	}
}

// Get returns the entry at index i
func (l *List[E]) Get(i int) E {
	var r E
	if l != nil && i >= 0 && i < len(*l) {
		r = (*l)[i]
	}
	return r
}

// IndexOf returns the index of e in the list or -1 if not present.
func (l *List[E]) IndexOf(e E) int {
	return slices.Index(*l, e)
}

func (l *List[E]) Contains(e E) bool {
	return Contains(*l, e)
}

// Remove every instance of  entry from the list
func (l *List[E]) Remove(v E) {
	slices.DeleteFunc(*l, func(e E) bool {
		return e == v
	})
}

// IsEmpty returns true if the list is empty
func (l *List[E]) IsEmpty() bool {
	return len(*l) == 0
}

// Size of the  list
func (l *List[E]) Size() int {
	return len(*l)
}

// Clear removes all entries from the list
func (l *List[E]) Clear() {
	*l = nil
}

// GetFirst the first entry or nil if empty
func (l *List[E]) GetFirst() E {
	var e E
	if len(*l) > 0 {
		e = (*l)[0]
	}
	return e
}

// GetLast the last entry or nil if empty
func (l *List[E]) GetLast() E {
	var e E
	n := len(*l) - 1
	if n > -1 {
		e = (*l)[n]
	}
	return e
}

// RemoveFirst remove the first entry and return it. returns nil if empty
func (l *List[E]) RemoveFirst() E {
	var e E
	if len(*l) > 0 {
		e = (*l)[0]
		*l = (*l)[1:]
	}
	return e
}

// RemoveLast remove the last entry and return it. returns nil if empty
func (l *List[E]) RemoveLast() E {
	var e E
	n := len(*l) - 1
	if n > -1 {
		e = (*l)[n]
		*l = (*l)[:n]
	}
	return e
}

// ForEach calls a function for each element in the List
func (l *List[E]) ForEach(f func(E) error) error {
	return ForEachEntry(*l, f)
}

// Slice returns a copy of the elements in a new slice
func (l *List[E]) Slice() []E {
	e := make([]E, l.Size())
	copy(e, *l)
	return e
}

// Search the list and return a new list containing those entries which the function returned true for
func (l *List[E]) Search(f func(E) bool) List[E] {
	var r List[E]

	_ = l.ForEach(func(e E) error {
		if f(e) {
			r.Add(e)
		}
		return nil
	})

	return r
}

// Sort sorts the list. The function should return true if the first element precedes the second.
func (l *List[E]) Sort(f func(E, E) bool) {
	*l = SortEntries(*l, f)
}

// Find will return the first element in the List that a predicate returns true for
func (l *List[E]) Find(f func(E) bool) E {
	var result E
	if !l.IsEmpty() {
		found := false
		// Note: the most recent is the last element so traverse backwards
		for i := len(*l) - 1; i >= 0 && !found; i-- {
			found = f((*l)[i])
		}
	}
	return result
}

// AddAll adds all entries in a list to this one.
// If func is defined, it can transform or filter the elements. If it returns nil then the element is not
// copied to the new list.
// If f is nil then no transform is performed.
func (l *List[E]) AddAll(b List[E], f func(E) E) {
	_ = b.ForEach(func(e E) error {
		if f != nil {
			e = f(e)
		}
		if !IsNil(e) {
			l.Add(e)
		}
		return nil
	})
}
