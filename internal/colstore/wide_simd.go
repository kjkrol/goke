//go:build goexperiment.simd && amd64

package colstore

import (
	"simd"
	"simd/archsimd"
	"slices"
	"unsafe"

	"github.com/kjkrol/goke/v3/internal/chunk"
)

const laneBytes = 32

type lane = [laneBytes]uint8

// wide is false where simd is emulated, GODEBUG=simd=0 included.
var wide = archsimd.X86.AVX2() && !simd.Emulated()

// Wide reports whether a lone slot's wide columns are copied through AVX2 registers.
func Wide() bool { return wide }

func hasWide(columns []ColDef) bool {
	return wide && slices.ContainsFunc(columns, ColDef.isWide)
}

func (c ColDef) isWide() bool { return c.Ptrs == nil && c.CompSize >= laneBytes }

// copySlotWide is copySlots for one slot, done when it returns true: each wide column goes a
// vector at a time, the last vector ending where the value ends.
func (t *Table) copySlotWide(dstPtr unsafe.Pointer, dstSlot chunk.Slot, srcPtr unsafe.Pointer, srcSlot chunk.Slot) bool {
	*(*uint64)(t.columns[entityColumnPos].At(dstPtr, dstSlot)) = *(*uint64)(t.columns[entityColumnPos].At(srcPtr, srcSlot))
	for i := int(firstDataColumnPos); i < len(t.columns); i++ {
		col := &t.columns[i]
		dst, src := col.At(dstPtr, dstSlot), col.At(srcPtr, srcSlot)
		if !col.isWide() {
			archsimd.ClearAVXUpperBits() // SSE code may follow
			col.Ptrs.Copy(dst, src, 1, col.CompSize)
			continue
		}
		last := col.CompSize - laneBytes
		for at := uintptr(0); at < last; at += laneBytes {
			archsimd.LoadUint8x32Array((*lane)(unsafe.Add(src, at))).StoreArray((*lane)(unsafe.Add(dst, at)))
		}
		archsimd.LoadUint8x32Array((*lane)(unsafe.Add(src, last))).StoreArray((*lane)(unsafe.Add(dst, last)))
	}
	archsimd.ClearAVXUpperBits()
	return true
}
