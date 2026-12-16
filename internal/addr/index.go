package addr

import (
	"unsafe"

	"github.com/kjkrol/uid"

	"github.com/kjkrol/goke/v3/internal/arch"
	"github.com/kjkrol/goke/v3/internal/colstore"
)

// Index is a flat slice keyed by the numeric index extracted from a [uid.UID64].
// It resolves an entity ID to its [Entry] in O(1) — no hash map, no scanning.
type Index struct {
	entries []Entry
}

func (s *Index) Init(initialCap int) {
	s.entries = make([]Entry, initialCap)
}

func (s *Index) Reset() {
	clear(s.entries)
}

// GetUnchecked returns the Entry for the given entity ID without validating
// that it is alive (no bounds check, no generation check). The caller must
// already know the entity is alive — e.g. it was returned by a prior Get on
// this Index. Misuse silently returns a stale or zero Entry.
func (s *Index) GetUnchecked(entityID uid.UID64) Entry {
	index, _ := entityID.Unpack()
	return s.entries[index]
}

// Lookup is the Entry entityID's generation matches, nil if none; a dead entity's carries
// arch.NullID. It stays s's, good until s changes.
func (s *Index) Lookup(entityID uid.UID64) *Entry {
	index, gen := entityID.Unpack()
	if uint(index) >= uint(len(s.entries)) {
		return nil
	}
	if e := &s.entries[index]; e.Gen == gen {
		return e
	}
	return nil
}

// LookupIn is Lookup of an entity in the archetype archID alone.
func (s *Index) LookupIn(id uid.UID64, archID arch.ID) *Entry {
	if i := uint(uint32(id)); i < uint(len(s.entries)) {
		if e := &s.entries[i]; e.Gen == uint32(id>>uid.GenerationShift)&uid.GenerationMask && e.ArchID == archID {
			return e
		}
	}
	return nil
}

// Get returns the Entry for the given entity ID, or false if the ID is invalid
// (wrong generation) or has no registered address.
func (s *Index) Get(entityID uid.UID64) (Entry, bool) {
	index, gen := entityID.Unpack()
	if uint(index) >= uint(len(s.entries)) {
		return Entry{}, false
	}
	e := s.entries[index]
	if e.ArchID == arch.NullID || e.Gen != gen {
		return Entry{}, false
	}
	return e, true
}

func (s *Index) Upsert(entityID uid.UID64, archId arch.ID, ptr unsafe.Pointer, slot colstore.Slot) {
	index, gen := entityID.Unpack()
	if uint(index) >= uint(len(s.entries)) {
		s.grow(index + 1)
	}
	s.entries[index] = Entry{ArchID: archId, ChunkPtr: ptr, Slot: uint16(slot), Gen: gen}
}

func (s *Index) Clear(entityID uid.UID64) {
	index, gen := entityID.Unpack()
	if uint(index) >= uint(len(s.entries)) {
		return
	}
	if s.entries[index].Gen == gen {
		s.entries[index] = Entry{ArchID: arch.NullID}
	}
}

func (s *Index) EnsureCap(minLen uint32) {
	if uint32(cap(s.entries)) < minLen {
		s.grow(minLen)
	}
}

func (s *Index) UpsertUnchecked(entityID uid.UID64, archId arch.ID, ptr unsafe.Pointer, slot colstore.Slot) {
	index, gen := entityID.Unpack()
	s.entries[index] = Entry{ArchID: archId, ChunkPtr: ptr, Slot: uint16(slot), Gen: gen}
}

func (s *Index) grow(minLen uint32) {
	newCap := max(uint32(len(s.entries))*2, minLen)
	newEntries := make([]Entry, newCap)
	copy(newEntries, s.entries)
	s.entries = newEntries
}
