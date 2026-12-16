package colstore

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"
	"unsafe"

	"github.com/kjkrol/uid"

	"github.com/kjkrol/goke/v3/internal/comp"
)

type wideComp [5]uint64

type nameComp struct{ Name string }

// TestDefragmenter_RandomHoles checks, over holes in runs of random lengths, that every survivor
// keeps its values, every move names where its entity now is, and every freed slot is zeroed.
func TestDefragmenter_RandomHoles(t *testing.T) {
	var defIdx comp.DefIndex
	defIdx.Init()
	defs := []comp.Def{
		defIdx.Intern(reflect.TypeFor[wideComp]()),
		defIdx.Intern(reflect.TypeFor[nameComp]()),
		defIdx.Intern(reflect.TypeFor[uint8]()),
	}
	wideOf := func(id uid.UID64) wideComp { return wideComp{uint64(id), uint64(id) * 3, 1, 2, uint64(id) * 5} }
	nameOf := func(id uid.UID64) string { return fmt.Sprint("entity-", uint64(id)) }

	type place struct {
		ptr  unsafe.Pointer
		slot Slot
	}
	var d Defragmenter
	for seed := range uint64(100) {
		rng := rand.New(rand.NewPCG(seed, 1))
		tbl := newTestTable(t, defs)
		chunkCap := int(tbl.chunkPack.Layout.ChunkCap)
		at := func(p place, i int) unsafe.Pointer { return tbl.ComponentAt(p.ptr, p.slot, defs[i].ID) }
		idAt := func(p place) *uid.UID64 { return (*uid.UID64)(tbl.columns[entityColumnPos].At(p.ptr, p.slot)) }

		count := 1 + rng.IntN(4*chunkCap)
		where := map[uid.UID64]place{}
		for range count {
			pos := tbl.chunkPack.AllocSlot()
			p := place{tbl.ChunkPtrAt(pos.Idx), pos.Slot}
			id := uid.UID64(len(where) + 1)
			*idAt(p) = id
			*(*wideComp)(at(p, 0)) = wideOf(id)
			*(*nameComp)(at(p, 1)) = nameComp{nameOf(id)}
			*(*uint8)(at(p, 2)) = uint8(id)
			where[id] = p
		}

		var holes []SlotRef
		longest := 1 << rng.IntN(9)
		for flat := rng.IntN(longest); flat < count; flat += 1 + rng.IntN(longest) {
			for range 1 + rng.IntN(longest) {
				if flat == count {
					break
				}
				idx := Idx(flat / chunkCap)
				h := SlotRef{Ptr: tbl.ChunkPtrAt(idx), Idx: idx, Slot: Slot(flat % chunkCap)}
				holes = append(holes, h)
				delete(where, *idAt(place{h.Ptr, h.Slot}))
				flat++
			}
		}
		if seed%2 == 0 {
			rng.Shuffle(len(holes), func(i, j int) { holes[i], holes[j] = holes[j], holes[i] })
		}

		for _, m := range d.Compact(tbl, holes) {
			if _, ok := where[m.ID]; !ok {
				t.Fatalf("seed %d: moved entity %d, which is a hole", seed, m.ID)
			}
			where[m.ID] = place{m.NewPtr, m.NewSlot}
		}

		if int(tbl.Len()) != len(where) {
			t.Fatalf("seed %d: Len %d, want %d", seed, tbl.Len(), len(where))
		}
		taken := map[place]bool{}
		for id, p := range where {
			taken[p] = true
			if *idAt(p) != id || *(*wideComp)(at(p, 0)) != wideOf(id) ||
				(*nameComp)(at(p, 1)).Name != nameOf(id) || *(*uint8)(at(p, 2)) != uint8(id) {
				t.Fatalf("seed %d: entity %d is not whole at its slot %d", seed, id, p.slot)
			}
		}
		for idx := range tbl.chunkPack.NumChunks() {
			for slot := range Slot(chunkCap) {
				p := place{tbl.ChunkPtrAt(idx), slot}
				if live := slot < tbl.chunkPack.ChunkLen(idx); live != taken[p] {
					t.Fatalf("seed %d: chunk %d slot %d: live %v, holds an entity %v", seed, idx, slot, live, taken[p])
				} else if !live && (*idAt(p) != 0 || *(*wideComp)(at(p, 0)) != wideComp{} ||
					*(*nameComp)(at(p, 1)) != nameComp{} || *(*uint8)(at(p, 2)) != 0) {
					t.Fatalf("seed %d: chunk %d slot %d is free but not zeroed", seed, idx, slot)
				}
			}
		}
	}
}
