package util

import (
	"fmt"
	"reflect"
)

// Size returns the size of data.
// data can be either a slice, string, map, channel or a struct which implements Size() int
//
// This will panic for any type that cannot be sized.
//
// Note: If the Size() function on a struct is defined with (s *struct) Size() int, then data must be a pointer.
// If it's the struct directly then this will panic.
func Size(data any) int {
	type sizeInt interface{ Size() int }
	if i, ok := data.(sizeInt); ok {
		return i.Size()
	}

	return sizeReflect(reflect.ValueOf(data))
}

func sizeReflect(v reflect.Value) int {
	switch v.Kind() {
	case reflect.Array,
		reflect.Chan,
		reflect.Map,
		reflect.Slice,
		reflect.String:
		return v.Len()

	case reflect.Pointer:
		return sizeReflect(v.Elem())

	default:
		panic(fmt.Errorf("cannot Size() type %v", v.Type()))
	}
}
