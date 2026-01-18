//go:build go1.24
// +build go1.24

package rt

import (
	"reflect"
	"testing"
	"unsafe"
)

func TestGoMapIteratorIteratesAllEntries(t *testing.T) {
	m := map[string]int{
		"alpha":   1,
		"bravo":   2,
		"charlie": 3,
	}
	mt := MapType(UnpackType(reflect.TypeOf(m)))
	it := GoMapIterator{}
	Mapiterinit(mt, UnpackEface(m).Value, &it)

	seen := make(map[string]int, len(m))
	for ; it.K != nil; Mapiternext(&it) {
		key := *(*string)(it.K)
		val := *(*int)(it.V)
		seen[key] = val
	}

	if len(seen) != len(m) {
		t.Fatalf("expected %d entries, got %d", len(m), len(seen))
	}
	for key, val := range m {
		if got, ok := seen[key]; !ok || got != val {
			t.Fatalf("missing or mismatched entry for %q: got %d, want %d", key, got, val)
		}
	}

	if mt.Key.Kind() != reflect.String {
		t.Fatalf("expected string keys, got %v", mt.Key.Kind())
	}
	if mt.Elem.Kind() != reflect.Int {
		t.Fatalf("expected int values, got %v", mt.Elem.Kind())
	}
	if unsafe.Sizeof(it) == 0 {
		t.Fatal("unexpected zero-sized iterator")
	}
}
