package addr

import (
	"unsafe"

	"github.com/kjkrol/goke/v3/internal/arch"
	"github.com/kjkrol/goke/v3/internal/colstore"
)

// Entry is the full storage address of an entity; Gen guards against stale
// access after ID recycling. ChunkPtr addresses the chunk's backing memory
// directly and stays valid across SwapChunks — hence no chunk index is stored.
// The order of the fields keeps it at 16 bytes: ArchID first would leave a gap before ChunkPtr.
type Entry struct {
	ChunkPtr unsafe.Pointer
	ArchID   arch.ID
	Slot     colstore.Slot
	Gen      uint32
}
