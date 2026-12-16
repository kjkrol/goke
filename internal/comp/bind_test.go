package comp_test

import (
	"strings"
	"testing"

	"github.com/kjkrol/goke/v3/internal/comp"
	"github.com/kjkrol/goke/v3/iter"
)

func TestBind_KeepsTheFirstPosition(t *testing.T) {
	var mi comp.DefIndex
	mi.Init()
	var pos iter.ArrayRef[position]
	var vel iter.ArrayRef[velocity]
	var optPos iter.OptArrayRef[position]
	var optVel iter.OptArrayRef[velocity]

	access := func(opts ...comp.AccessOpt) (err error) {
		var s comp.AccessSpec
		for _, opt := range opts {
			if err = opt(&s, &mi); err != nil {
				return err
			}
		}
		return nil
	}
	if err := access(comp.Track(&pos), comp.Track(&vel), comp.Optional(&optPos)); err == nil {
		t.Error("expected an error for a component both required and optional")
	}
	if err := access(comp.Optional(&optPos), comp.Optional(&optVel)); err != nil {
		t.Fatal(err)
	}
	if err := access(comp.Track(&pos), comp.Track(&vel)); err != nil {
		t.Errorf("expected the same positions to be accepted again, got %v", err)
	}
	if err := access(comp.Track(&pos), comp.Track(&pos)); err == nil || !strings.Contains(err.Error(), "already in") {
		t.Errorf("expected a component tracked twice to be reported as such, got %v", err)
	}

	var edit comp.EditSpec
	for name, err := range map[string]error{
		"Track":    access(comp.Track(&vel)),
		"Optional": access(comp.Optional(&optVel)),
		"Add":      comp.Add(&vel)(&edit, &mi),
	} {
		if err == nil || !strings.Contains(err.Error(), "already bound at position 1 and cannot be at 0") {
			t.Errorf("%s at another position: got %v", name, err)
		}
	}
	if vel.Idx != 1 || optVel.Idx != 1 {
		t.Errorf("expected the first positions kept, got %d and %d", vel.Idx, optVel.Idx)
	}
}
