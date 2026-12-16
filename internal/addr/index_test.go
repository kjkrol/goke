package addr

import (
	"testing"
	"unsafe"

	"github.com/kjkrol/uid"

	"github.com/kjkrol/goke/v3/internal/arch"
	"github.com/kjkrol/goke/v3/internal/colstore"
)

func newPool() uid.UID64Pool {
	pool := uid.UID64Pool{}
	pool.Init(16, 16)
	return pool
}

func newIndex(cap int) Index {
	var idx Index
	idx.Init(cap)
	return idx
}

// testPtr returns a distinct non-nil unsafe.Pointer for use as a fake chunk
// address in tests. The sentinel value is meaningful only within the test.
func testPtr(n uintptr) unsafe.Pointer { return unsafe.Pointer(&fakeChunks[n]) }

func TestIndex_UpsertAndGet(t *testing.T) {
	s := newIndex(8)
	pool := newPool()
	e := pool.Next()

	s.Upsert(e, arch.ID(2), testPtr(0), colstore.Slot(3))

	entry, ok := s.Get(e)
	if !ok {
		t.Fatal("expected entry to be found")
	}
	if entry.ArchID != arch.ID(2) {
		t.Errorf("expected ArchID 2, got %d", entry.ArchID)
	}
	if entry.ChunkPtr != testPtr(0) {
		t.Errorf("expected Ptr %v, got %v", testPtr(0), entry.ChunkPtr)
	}
	if colstore.Slot(entry.Slot) != colstore.Slot(3) {
		t.Errorf("expected Slot 3, got %d", entry.Slot)
	}
}

func TestIndex_GetMissingEntity(t *testing.T) {
	s := newIndex(8)
	pool := newPool()
	e := pool.Next()

	_, ok := s.Get(e)
	if ok {
		t.Error("expected no entry for entity that was never stored")
	}
}

func TestIndex_GetStaleGeneration(t *testing.T) {
	s := newIndex(8)
	pool := newPool()
	old := pool.Next()
	pool.Release(old)
	current := pool.Next()

	s.Upsert(old, arch.ID(2), testPtr(0), colstore.Slot(0))

	_, ok := s.Get(current)
	if ok {
		t.Error("expected stale generation to not match")
	}
}

func TestIndex_Clear(t *testing.T) {
	s := newIndex(8)
	pool := newPool()
	e := pool.Next()

	s.Upsert(e, arch.ID(3), testPtr(0), colstore.Slot(0))
	s.Clear(e)

	_, ok := s.Get(e)
	if ok {
		t.Error("expected entry to be gone after Clear")
	}
}

func TestIndex_ClearIgnoresStaleGeneration(t *testing.T) {
	s := newIndex(8)
	pool := newPool()
	old := pool.Next()
	pool.Release(old)
	current := pool.Next()

	s.Upsert(current, arch.ID(3), testPtr(0), colstore.Slot(0))
	s.Clear(old)

	_, ok := s.Get(current)
	if !ok {
		t.Error("Clear with stale generation should not remove current entry")
	}
}

func TestIndex_GrowsOnDemand(t *testing.T) {
	s := newIndex(2)
	var pool uid.UID64Pool
	pool.Init(64, 16)
	var e uid.UID64
	for range 11 {
		e = pool.Next()
	}

	s.Upsert(e, arch.ID(1), testPtr(0), colstore.Slot(0))

	entry, ok := s.Get(e)
	if !ok {
		t.Fatal("expected entry after grow")
	}
	if entry.ArchID != arch.ID(1) {
		t.Errorf("expected ArchID 1, got %d", entry.ArchID)
	}
}

func TestIndex_Reset(t *testing.T) {
	s := newIndex(8)
	pool := newPool()
	e := pool.Next()

	s.Upsert(e, arch.ID(2), testPtr(0), colstore.Slot(0))
	s.Reset()

	_, ok := s.Get(e)
	if ok {
		t.Error("expected no entry after Reset")
	}
}

func TestIndex_Get_IndexBeyondEntries(t *testing.T) {
	s := newIndex(2)
	farID := uid.UID64(100) // index 100, generation 0 — never allocated, beyond len(entries)

	if _, ok := s.Get(farID); ok {
		t.Error("expected no entry for an index beyond the entries slice")
	}
}

func TestIndex_Clear_IndexBeyondEntries(t *testing.T) {
	s := newIndex(2)
	farID := uid.UID64(100)

	s.Clear(farID) // must not panic, and must not grow the slice
}

func TestIndex_EnsureCap(t *testing.T) {
	s := newIndex(2)

	s.EnsureCap(10)
	if cap(s.entries) < 10 {
		t.Errorf("expected cap >= 10 after EnsureCap, got %d", cap(s.entries))
	}

	before := cap(s.entries)
	s.EnsureCap(1) // already sufficient — must be a no-op
	if cap(s.entries) != before {
		t.Errorf("expected EnsureCap to leave cap unchanged when already sufficient, got %d (was %d)", cap(s.entries), before)
	}
}

func TestIndex_UpsertUnchecked(t *testing.T) {
	s := newIndex(8)
	pool := newPool()
	e := pool.Next()

	s.UpsertUnchecked(e, arch.ID(4), testPtr(1), colstore.Slot(2))

	entry, ok := s.Get(e)
	if !ok {
		t.Fatal("expected entry after UpsertUnchecked")
	}
	if entry.ArchID != arch.ID(4) || entry.ChunkPtr != testPtr(1) || colstore.Slot(entry.Slot) != colstore.Slot(2) {
		t.Errorf("expected entry to match, got %+v", entry)
	}
}

func TestIndex_GetUnchecked(t *testing.T) {
	s := newIndex(8)
	pool := newPool()
	e := pool.Next()

	s.Upsert(e, arch.ID(2), testPtr(0), colstore.Slot(3))

	entry := s.GetUnchecked(e)
	if entry.ArchID != arch.ID(2) {
		t.Errorf("expected ArchID 2, got %d", entry.ArchID)
	}
	if entry.ChunkPtr != testPtr(0) {
		t.Errorf("expected Ptr %v, got %v", testPtr(0), entry.ChunkPtr)
	}
	if colstore.Slot(entry.Slot) != colstore.Slot(3) {
		t.Errorf("expected Slot 3, got %d", entry.Slot)
	}
}

func TestIndex_Upsert_Overwrite(t *testing.T) {
	s := newIndex(8)
	pool := newPool()
	e := pool.Next()

	s.Upsert(e, arch.ID(1), testPtr(0), colstore.Slot(0))
	s.Upsert(e, arch.ID(2), testPtr(1), colstore.Slot(5))

	entry, ok := s.Get(e)
	if !ok {
		t.Fatal("expected entry after overwrite")
	}
	if entry.ArchID != arch.ID(2) || entry.ChunkPtr != testPtr(1) || colstore.Slot(entry.Slot) != colstore.Slot(5) {
		t.Errorf("expected overwritten entry, got %+v", entry)
	}
}

func TestEntry_IsAtMost16Bytes(t *testing.T) {
	if size := unsafe.Sizeof(Entry{}); size > 16 {
		t.Errorf("Entry takes %d bytes", size)
	}
}

func TestIndex_Upsert_KeepsTheLastSlot(t *testing.T) {
	s := newIndex(8)
	pool := newPool()
	e := pool.Next()

	s.Upsert(e, arch.ID(1), testPtr(0), colstore.MaxSlots-1)
	if got := s.GetUnchecked(e).Slot; got != colstore.MaxSlots-1 {
		t.Errorf("Slot = %d, want %d", got, colstore.MaxSlots-1)
	}
}

func TestIndex_Lookup(t *testing.T) {
	s := newIndex(8)
	pool := newPool()
	e := pool.Next()
	s.Upsert(e, arch.ID(2), testPtr(1), colstore.Slot(3))
	stale := e + 1<<uid.GenerationShift
	beyond := uid.UID64(100)

	want := Entry{ArchID: 2, ChunkPtr: testPtr(1), Slot: 3, Gen: s.entries[uint32(e)].Gen}
	if got := s.Lookup(e); got == nil || *got != want {
		t.Errorf("Lookup = %+v, want %+v", got, want)
	}
	if got := s.LookupIn(e, 2); got == nil || *got != want {
		t.Errorf("LookupIn = %+v, want %+v", got, want)
	}
	if s.LookupIn(e, 1) != nil {
		t.Error("LookupIn finds the entity in an archetype it is not in")
	}
	for _, id := range []uid.UID64{stale, beyond} {
		if s.Lookup(id) != nil || s.LookupIn(id, 2) != nil {
			t.Errorf("%v is found", id)
		}
	}

	s.Clear(e)
	if got := s.Lookup(e); got != nil && got.ArchID != arch.NullID {
		t.Errorf("a cleared entity is found in archetype %d", got.ArchID)
	}
	if s.LookupIn(e, 2) != nil {
		t.Error("LookupIn finds a cleared entity")
	}
}
