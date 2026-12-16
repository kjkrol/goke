package goke_test

import (
	"errors"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/kjkrol/goke/v3"
	"github.com/kjkrol/uid"
)

// saveAll spawns n entities of T, each written by value, and saves the world to path.
func saveAll[T any](t *testing.T, path string, n int, value func(i int) T) []uid.UID64 {
	t.Helper()
	ecs := goke.New()
	var col goke.Comp[T]
	var ids []uid.UID64
	ecs.Setup(goke.SystemFn{OnInit: func(si *goke.SysInit) {
		factory := si.NewFactory(&col)
		factory.Create(n)
		for factory.Next() {
			values := col.Slice(&factory.Cursor)
			for i := range values {
				values[i] = value(len(ids) + i)
			}
			ids = append(ids, factory.IDs...)
		}
	}})
	ecs.Pause()
	if err := ecs.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}
	return ids
}

// loaded reads T of every entity of ids from ecs.
func loaded[T any](t *testing.T, ecs *goke.ECS, ids []uid.UID64) []T {
	t.Helper()
	var col goke.Comp[T]
	var query *goke.Query
	ecs.Setup(goke.SystemFn{OnInit: func(si *goke.SysInit) {
		query = si.NewQueryBuilder(&col).Build()
	}})
	out := make([]T, len(ids))
	for i, id := range ids {
		v := seekComp(query, &col, id)
		if v == nil {
			t.Fatalf("entity %d (%v): missing after Load", i, id)
		}
		out[i] = *v
	}
	return out
}

func saveNarrowFloors(t *testing.T, path string) {
	type Floor struct {
		Links  uint8
		Allows uint32
	}
	saveAll(t, path, 4, func(i int) Floor { return Floor{Links: uint8(i), Allows: 7} })
}

// The case that started layouts: a field widened in a struct whose size its padding kept, which
// a size check alone let through to read 4 bytes where 1 was written.
func TestLoad_RefusesAFieldWidenedInAStructOfOneSize(t *testing.T) {
	type Floor struct {
		Links  uint32
		Allows uint32
	}
	if unsafe.Sizeof(Floor{}) != 8 {
		t.Fatalf("Floor is of %d bytes, the saved one of 8", unsafe.Sizeof(Floor{}))
	}
	narrow := filepath.Join(t.TempDir(), "narrow.bin")
	saveNarrowFloors(t, narrow)

	ecs := goke.New()
	err := ecs.Load(narrow, goke.LoadComp[Floor]())
	var refusal *goke.LayoutError
	if !errors.As(err, &refusal) {
		t.Fatalf("Load: error %v, want a LayoutError", err)
	}
	want := goke.LayoutError{
		Component: "goke_test.Floor",
		Field:     "Links",
		Saved:     "Links uint8",
		Now:       "Links uint32",
	}
	if *refusal != want {
		t.Errorf("refused as %+v, want %+v", *refusal, want)
	}
	const message = `goke: Load: component "goke_test.Floor" was saved in another layout than ` +
		"its type has now: the save has Links uint8 where the type has Links uint32"
	if err.Error() != message {
		t.Errorf("refused in words\n%q, want\n%q", err, message)
	}

	wide := filepath.Join(t.TempDir(), "wide.bin")
	ids := saveAll(t, wide, 2, func(i int) Floor {
		return Floor{Links: 1 << 20, Allows: uint32(i)}
	})
	if err := ecs.Load(wide, goke.LoadComp[Floor]()); err != nil {
		t.Fatalf("the refused ECS loading a save of the type now: %v", err)
	}
	for i, f := range loaded[Floor](t, ecs, ids) {
		if f != (Floor{Links: 1 << 20, Allows: uint32(i)}) {
			t.Errorf("entity %d: %+v after Load", i, f)
		}
	}
}

type level uint8

func saveCounts(t *testing.T, path string) []uid.UID64 {
	type Count struct {
		N int
		L level
		_ [2]byte
		B uint32
	}
	return saveAll(t, path, 3, func(i int) Count {
		return Count{N: -1 << 40, L: level(i), B: uint32(i) * 1000}
	})
}

// int is written as 64 bits, a named uint8 as a uint8, a blank field not at all: a type changed
// only so writes what its save holds and loads it.
func TestLoad_TakesAChangeThatWritesTheSame(t *testing.T) {
	type Count struct {
		N int64
		L uint8
		B uint32
	}
	path := filepath.Join(t.TempDir(), "save.bin")
	ids := saveCounts(t, path)

	ecs := goke.New()
	if err := ecs.Load(path, goke.LoadComp[Count]()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	for i, c := range loaded[Count](t, ecs, ids) {
		if want := (Count{N: -1 << 40, L: uint8(i), B: uint32(i) * 1000}); c != want {
			t.Errorf("entity %d: %+v after Load, want %+v", i, c, want)
		}
	}
}

// testdata/format1.sav is a save written by goke v3.6.2.
func TestLoad_RefusesASaveOfFormatOne(t *testing.T) {
	err := goke.New().Load(filepath.Join("testdata", "format1.sav"), goke.LoadComp[Position]())
	var format *goke.FormatError
	if !errors.As(err, &format) || *format != (goke.FormatError{Version: 1, Supported: 2}) {
		t.Fatalf("Load: error %v, want a FormatError of 1 against 2", err)
	}
	const message = "goke: Load: the save is of format 1, written before saves carried their " +
		"components' layouts: it cannot be checked against the component types now and is " +
		"refused (this build reads format 2)"
	if err.Error() != message {
		t.Errorf("refused in words\n%q, want\n%q", err, message)
	}
}
