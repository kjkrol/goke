package comp

import (
	"reflect"
	"unsafe"
)

// Ptrs are the byte offsets of the pointers in a component's value, which must be written through
// the GC's write barriers. A nil Ptrs is a component without any: its values are plain bytes.
type Ptrs []uintptr

// newPtrs finds the pointers of t; nil if it has none.
func newPtrs(t reflect.Type) *Ptrs {
	if p := appendPtrs(nil, t, 0); len(p) > 0 {
		return &p
	}
	return nil
}

func appendPtrs(p Ptrs, t reflect.Type, at uintptr) Ptrs {
	switch t.Kind() {
	case reflect.String, reflect.Slice, reflect.Pointer, reflect.Map, reflect.Chan, reflect.Func, reflect.UnsafePointer:
		return append(p, at)
	case reflect.Interface:
		return append(p, at, at+unsafe.Sizeof(at))
	case reflect.Array:
		for i := range t.Len() {
			p = appendPtrs(p, t.Elem(), at+uintptr(i)*t.Elem().Size())
		}
	case reflect.Struct:
		for i := range t.NumField() {
			p = appendPtrs(p, t.Field(i).Type, at+t.Field(i).Offset)
		}
	}
	return p
}

// Copy copies n values of size bytes each from src to dst. Ranges may overlap only with dst
// below src.
func (p *Ptrs) Copy(dst, src unsafe.Pointer, n int, size uintptr) {
	if p != nil {
		p.copyValues(dst, src, n, size)
	} else {
		copy(unsafe.Slice((*byte)(dst), uintptr(n)*size), unsafe.Slice((*byte)(src), uintptr(n)*size))
	}
}

// Clear zeroes n values of size bytes each at ptr.
func (p *Ptrs) Clear(ptr unsafe.Pointer, n int, size uintptr) {
	if p != nil {
		p.clearPtrs(ptr, n, size)
	}
	clear(unsafe.Slice((*byte)(ptr), uintptr(n)*size))
}

// copyValues stores each value's pointers through write barriers, then its bytes: the pointers
// among them are written over with themselves, which the GC need not see.
//
//go:noinline
func (p *Ptrs) copyValues(dst, src unsafe.Pointer, n int, size uintptr) {
	for i := range uintptr(n) {
		d, s := unsafe.Add(dst, i*size), unsafe.Add(src, i*size)
		for _, at := range *p {
			*(*unsafe.Pointer)(unsafe.Add(d, at)) = *(*unsafe.Pointer)(unsafe.Add(s, at))
		}
		copy(unsafe.Slice((*byte)(d), size), unsafe.Slice((*byte)(s), size))
	}
}

//go:noinline
func (p *Ptrs) clearPtrs(ptr unsafe.Pointer, n int, size uintptr) {
	for i := range uintptr(n) {
		for _, at := range *p {
			*(*unsafe.Pointer)(unsafe.Add(ptr, i*size+at)) = nil
		}
	}
}
