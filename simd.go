package goke

import "github.com/kjkrol/goke/v3/internal/colstore"

// SIMD reports whether an entity moved on its own has its components of 32 bytes and more copied
// a vector at a time: built with GOEXPERIMENT=simd on amd64 and run on a CPU with AVX2.
func SIMD() bool { return colstore.Wide() }
