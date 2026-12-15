//go:build goexperiment.simd && amd64

package goke_test

import (
	"simd"
	"simd/archsimd"
	"testing"

	"github.com/kjkrol/goke/v3"
)

func TestSIMD_OnWithAVX2(t *testing.T) {
	if got, want := goke.SIMD(), archsimd.X86.AVX2() && !simd.Emulated(); got != want {
		t.Errorf("SIMD() = %v, want %v", got, want)
	}
}
