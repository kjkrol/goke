//go:build !(goexperiment.simd && amd64)

package colstore

import (
	"unsafe"

	"github.com/kjkrol/goke/v3/internal/chunk"
)

// Wide is false without the simd experiment on amd64: every slot is copied plainly.
func Wide() bool { return false }

func hasWide([]ColDef) bool { return false }

func (t *Table) copySlotWide(_ unsafe.Pointer, _ chunk.Slot, _ unsafe.Pointer, _ chunk.Slot) bool {
	return false
}
