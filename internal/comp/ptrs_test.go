package comp

import (
	"reflect"
	"slices"
	"strconv"
	"testing"
	"unsafe"
)

type named struct {
	ID   uint32
	Name string
}

func namedValues(n int) []named {
	out := make([]named, n)
	for i := range out {
		out[i] = named{ID: uint32(i + 1), Name: "name-" + strconv.Itoa(i)}
	}
	return out
}

func TestPtrs_CopyAndClear(t *testing.T) {
	size := unsafe.Sizeof(named{})
	for name, ptrs := range map[string]*Ptrs{"plain": nil, "typed": newPtrs(reflect.TypeFor[named]())} {
		for _, n := range []int{0, 1, 2, 3, 63, 64, 65, 200} {
			t.Run(name+"/"+strconv.Itoa(n), func(t *testing.T) {
				src, dst := namedValues(n+1), make([]named, n+1)
				ptrs.Copy(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), n, size)
				for i := range n {
					if dst[i] != src[i] {
						t.Fatalf("value %d: got %v, want %v", i, dst[i], src[i])
					}
				}
				if dst[n] != (named{}) {
					t.Fatalf("copied past the range: %v", dst[n])
				}

				ptrs.Clear(unsafe.Pointer(&src[0]), n, size)
				for i := range n {
					if src[i] != (named{}) {
						t.Fatalf("value %d not cleared: %v", i, src[i])
					}
				}
				if src[n] == (named{}) {
					t.Fatal("cleared past the range")
				}
			})
		}
	}
}

func TestPtrs_CopyDownOverlapping(t *testing.T) {
	const n, shift = 150, 7
	ptrs := newPtrs(reflect.TypeFor[named]())
	got, want := namedValues(n+shift), namedValues(n+shift)
	ptrs.Copy(unsafe.Pointer(&got[0]), unsafe.Pointer(&got[shift]), n, unsafe.Sizeof(named{}))
	for i := range n {
		if got[i] != want[i+shift] {
			t.Fatalf("value %d: got %v, want %v", i, got[i], want[i+shift])
		}
	}
}

func TestPtrs_NoAllocs(t *testing.T) {
	const n = 100
	size := unsafe.Sizeof(named{})
	ptrs := newPtrs(reflect.TypeFor[named]())
	src, dst := namedValues(n), make([]named, n)
	if a := testing.AllocsPerRun(100, func() {
		ptrs.Copy(unsafe.Pointer(&dst[0]), unsafe.Pointer(&src[0]), n, size)
		ptrs.Clear(unsafe.Pointer(&dst[0]), n, size)
	}); a != 0 {
		t.Errorf("expected no allocations, got %v", a)
	}
}

type marshalled struct {
	A    int32
	Ptr  *int
	Any  any
	List [2][]int
	M    map[int]int
	N    uintptr
}

func TestPtrs_Offsets(t *testing.T) {
	word := unsafe.Sizeof(uintptr(0))
	for _, tc := range []struct {
		typ  reflect.Type
		want Ptrs
	}{
		{reflect.TypeFor[string](), Ptrs{0}},
		{reflect.TypeFor[named](), Ptrs{unsafe.Offsetof(named{}.Name)}},
		{reflect.TypeFor[[3]named](), Ptrs{word, word + 3*word, word + 6*word}},
		{reflect.TypeFor[marshalled](), Ptrs{word, 2 * word, 3 * word, 4 * word, 7 * word, 10 * word}},
	} {
		if got := newPtrs(tc.typ); got == nil || !slices.Equal(*got, tc.want) {
			t.Errorf("%v: got %v, want %v", tc.typ, got, tc.want)
		}
	}
	if got := newPtrs(reflect.TypeFor[[4]complex128]()); got != nil {
		t.Errorf("expected nil for a type without pointers, got %v", *got)
	}
}

func TestIntern_PtrsOnlyWhereThereAreSome(t *testing.T) {
	var idx DefIndex
	idx.Init()
	if d := idx.Intern(reflect.TypeFor[named]()); d.Ptrs == nil {
		t.Error("expected Ptrs for a component with a string")
	}
	if d := idx.Intern(reflect.TypeFor[uint64]()); d.Ptrs != nil {
		t.Error("expected no Ptrs for a component without pointers")
	}
}
