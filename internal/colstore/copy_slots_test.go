package colstore

import (
	"bytes"
	"reflect"
	"testing"
	"unsafe"

	"github.com/kjkrol/uid"

	"github.com/kjkrol/goke/v3/internal/comp"
)

// TestTable_CopySlots checks, for columns of many widths with and without one holding a string,
// that a slot arrives whole and its neighbours stay as they were.
func TestTable_CopySlots(t *testing.T) {
	var idx comp.DefIndex
	idx.Init()
	named := idx.Intern(reflect.TypeFor[nameComp]())
	for _, size := range []uintptr{1, 8, 31, 32, 33, 40, 64, 100, 256, 1000} {
		for _, withName := range []bool{false, true} {
			defs := []comp.Def{{ID: 100, Size: size, Align: 1}, {ID: 101, Size: 3, Align: 1}}
			if withName {
				defs = append(defs, named)
				defs[0].Type, defs[1].Type = reflect.ArrayOf(int(size), reflect.TypeFor[byte]()), reflect.TypeFor[[3]byte]()
			}
			tbl := newTestTable(t, defs)
			src := tbl.ChunkPtrAt(0)
			tbl.chunkPack.AddChunks(1)
			dst := tbl.ChunkPtrAt(1)
			value := func(ptr unsafe.Pointer, col int, slot Slot) []byte {
				c := &tbl.columns[col]
				return unsafe.Slice((*byte)(c.At(ptr, slot)), c.CompSize)
			}
			for slot := range Slot(3) {
				*(*uid.UID64)(tbl.columns[entityColumnPos].At(src, slot)) = uid.UID64(slot + 1)
				for col := 1; col <= 2; col++ {
					for i, v := 0, value(src, col, slot); i < len(v); i++ {
						v[i] = byte(1 + (i+int(slot)*7+col*13)%255)
					}
				}
				if withName {
					(*nameComp)(tbl.ComponentAt(src, slot, named.ID)).Name = string('a' + rune(slot))
				}
			}

			tbl.copySlots(dst, 1, src, 2, 1)

			if got := *(*uid.UID64)(tbl.columns[entityColumnPos].At(dst, 1)); got != 3 {
				t.Errorf("size %d: entity %d, want 3", size, got)
			}
			for col := 1; col <= 2; col++ {
				if !bytes.Equal(value(dst, col, 1), value(src, col, 2)) {
					t.Errorf("size %d, column %d: the value differs", size, col)
				}
				for _, slot := range []Slot{0, 2} {
					if v := value(dst, col, slot); !bytes.Equal(v, make([]byte, len(v))) {
						t.Errorf("size %d, column %d: slot %d was written", size, col, slot)
					}
				}
			}
			if withName && (*nameComp)(tbl.ComponentAt(dst, 1, named.ID)).Name != "c" {
				t.Errorf("size %d: the string differs", size)
			}
		}
	}
}
