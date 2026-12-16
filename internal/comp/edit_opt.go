package comp

import (
	"fmt"
	"reflect"

	"github.com/kjkrol/goke/v3/iter"
)

// EditSpec is the set of structural changes an Editor applies to an entity:
// components to add (with their column bound for value writes) and to remove.
type EditSpec struct {
	AddDefs []Def
	DelDefs []Def
}

// EditOpt configures an EditSpec — the structural counterpart of [AccessOpt]
// ([AccessOpt] accesses component values; EditOpt adds or removes components).
type EditOpt func(*EditSpec, *DefIndex) error

// Init applies opts to the EditSpec in place. Panics if any opt returns an error.
func (s *EditSpec) Init(mi *DefIndex, opts ...EditOpt) {
	for _, opt := range opts {
		if err := opt(s, mi); err != nil {
			panic(fmt.Sprintf("comp: edit option: %v", err))
		}
	}
}

// Add registers T as a component to add, binding col so its value can be
// written after the edit. col.Idx is T's position among the added data
// columns, or -1 if T is zero-size (a tag has no column).
func Add[T any](col *iter.ArrayRef[T]) EditOpt {
	return AddOf(reflect.TypeFor[T](), &col.Idx, &col.Bound)
}

// AddOf is Add for a component known by its type: idx gets its position among the added data
// columns, -1 for a tag; once bound only the same one.
func AddOf(t reflect.Type, idx *int, bound *bool) EditOpt {
	return func(s *EditSpec, mi *DefIndex) error {
		def := mi.Intern(t)
		at := -1
		if def.Size > 0 {
			at = 0
			for _, d := range s.AddDefs {
				if d.Size > 0 {
					at++
				}
			}
		}
		s.AddDefs = append(s.AddDefs, def)
		return bind(t, idx, bound, at)
	}
}

func Del[T any]() EditOpt {
	return func(s *EditSpec, mi *DefIndex) error {
		s.DelDefs = append(s.DelDefs, mi.Intern(reflect.TypeFor[T]()))
		return nil
	}
}
