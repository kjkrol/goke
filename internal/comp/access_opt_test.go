package comp_test

import (
	"reflect"
	"testing"

	"github.com/kjkrol/goke/v3/internal/comp"
	"github.com/kjkrol/goke/v3/iter"
)

func TestAccessOpt_Include(t *testing.T) {
	var mi comp.DefIndex
	mi.Init()
	var s comp.AccessSpec

	if err := comp.Include[position]()(&s, &mi); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(s.TagIDs) != 1 {
		t.Errorf("expected Include to add a TagID, got %v", s.TagIDs)
	}
	if len(s.CompInfos) != 0 {
		t.Errorf("expected Include to not track a data column, got %v", s.CompInfos)
	}
}

func TestAccessOpt_Track(t *testing.T) {
	var mi comp.DefIndex
	mi.Init()
	var s comp.AccessSpec
	var col1 iter.ArrayRef[position]
	var col2 iter.ArrayRef[velocity]

	if err := comp.Track(&col1)(&s, &mi); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col1.Idx != 0 {
		t.Errorf("expected first Track to set Idx 0, got %d", col1.Idx)
	}

	if err := comp.Track(&col2)(&s, &mi); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col2.Idx != 1 {
		t.Errorf("expected second Track to set Idx 1, got %d", col2.Idx)
	}
	if len(s.CompInfos) != 2 {
		t.Errorf("expected 2 tracked data columns, got %v", s.CompInfos)
	}
}

func TestAccessOpt_Optional(t *testing.T) {
	var mi comp.DefIndex
	mi.Init()
	var s comp.AccessSpec
	var col1 iter.OptArrayRef[position]
	var col2 iter.OptArrayRef[velocity]

	if err := comp.Optional(&col1)(&s, &mi); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col1.Idx != 0 {
		t.Errorf("expected first Optional to set Idx 0, got %d", col1.Idx)
	}

	if err := comp.Optional(&col2)(&s, &mi); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if col2.Idx != 1 {
		t.Errorf("expected second Optional to set Idx 1, got %d", col2.Idx)
	}
	if len(s.OptCompInfos) != 2 {
		t.Errorf("expected 2 optional data columns, got %v", s.OptCompInfos)
	}
	if len(s.CompInfos) != 0 || len(s.TagIDs) != 0 {
		t.Errorf("expected Optional to not require presence, got CompInfos=%v TagIDs=%v", s.CompInfos, s.TagIDs)
	}
}

func TestAccessOpt_Exclude(t *testing.T) {
	var mi comp.DefIndex
	mi.Init()
	var s comp.AccessSpec

	if err := comp.Exclude[position]()(&s, &mi); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(s.ExCompIDs) != 1 {
		t.Errorf("expected Exclude to add an ExCompID, got %v", s.ExCompIDs)
	}
}

func TestAccessOpt_TrackOf(t *testing.T) {
	var mi comp.DefIndex
	mi.Init()
	var s comp.AccessSpec
	var col1 iter.ArrayRef[position]
	idx := -1

	if err := comp.Track(&col1)(&s, &mi); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := comp.TrackOf(reflect.TypeFor[velocity](), &idx, new(bool))(&s, &mi); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != 1 {
		t.Errorf("expected TrackOf after one Track to set idx 1, got %d", idx)
	}
	if len(s.CompInfos) != 2 || s.CompInfos[1].Type != reflect.TypeFor[velocity]() {
		t.Errorf("expected velocity as the second tracked column, got %v", s.CompInfos)
	}
}

func TestAccessOpt_OptionalOf(t *testing.T) {
	var mi comp.DefIndex
	mi.Init()
	var s comp.AccessSpec
	var col1 iter.OptArrayRef[position]
	idx := -1

	if err := comp.Optional(&col1)(&s, &mi); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := comp.OptionalOf(reflect.TypeFor[velocity](), &idx, new(bool))(&s, &mi); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != 1 {
		t.Errorf("expected OptionalOf after one Optional to set idx 1, got %d", idx)
	}
	if len(s.OptCompInfos) != 2 || s.OptCompInfos[1].Type != reflect.TypeFor[velocity]() {
		t.Errorf("expected velocity as the second optional column, got %v", s.OptCompInfos)
	}
}
