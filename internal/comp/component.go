package comp

import (
	"reflect"
)

type ID uint16

const (
	MaskSize         = 8
	MaxComponents    = 64 * MaskSize
	EntityID      ID = ^ID(0) // sentinel — max uint16, outside the valid component ID range (0..MaxComponents-1)
)

type Def struct {
	ID    ID
	Size  uintptr
	Align uintptr
	Type  reflect.Type
	// NeedsScan is true when the GC must follow a field out of the component's
	// own bytes — a string, or a type behind encoding.BinaryMarshaler.
	NeedsScan bool
	// Ptrs copies and clears the component's values; nil if they hold no pointer.
	Ptrs *Ptrs
}
