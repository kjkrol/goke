//go:build !(goexperiment.simd && amd64)

package colstore

import "testing"

func TestWide_OffWithoutTheExperiment(t *testing.T) {
	var tbl Table
	if Wide() || hasWide([]ColDef{{CompSize: 64}}) || tbl.copySlotWide(nil, 0, nil, 0) {
		t.Error("a plain build copies slots through vectors")
	}
}
