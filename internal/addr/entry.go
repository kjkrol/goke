package addr

import (
	"unsafe"

	"github.com/kjkrol/goke/v3/internal/arch"
	"github.com/kjkrol/goke/v3/internal/colstore"
)

// Entry is the full storage address of an entity; Gen guards against stale
// access after ID recycling. ChunkPtr addresses the chunk's backing memory
// directly and stays valid across SwapChunks — hence no chunk index is stored.
// It is 16 bytes: four to a cache line.
type Entry struct {
	ChunkPtr unsafe.Pointer
	Gen      uint32
	Slot     uint16
	ArchID   arch.ID
}

// a slot fits the Entry's 16 bits
const _ = uint16(colstore.MaxSlots - 1)
