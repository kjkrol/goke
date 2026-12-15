//go:build !(goexperiment.simd && amd64)

package goke_test

import (
	"testing"

	"github.com/kjkrol/goke/v3"
)

func TestSIMD_OffWithoutTheExperiment(t *testing.T) {
	if goke.SIMD() {
		t.Error("SIMD() = true in a build without GOEXPERIMENT=simd on amd64")
	}
}
