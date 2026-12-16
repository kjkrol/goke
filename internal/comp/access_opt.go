package comp

import (
	"fmt"
	"reflect"

	"github.com/kjkrol/goke/v3/iter"
)

// AccessOpt configures a AccessSpec's entity filter by including or excluding component types.
type AccessOpt func(*AccessSpec, *DefIndex) error

func Include[T any]() AccessOpt {
	return func(s *AccessSpec, mi *DefIndex) error {
		compDef := mi.Intern(reflect.TypeFor[T]())
		return s.Tag(compDef.ID)
	}
}

// Track registers T as a tracked data column and binds col to its position.
func Track[T any](col *iter.ArrayRef[T]) AccessOpt {
	return TrackOf(reflect.TypeFor[T](), &col.Idx, &col.Bound)
}

// TrackOf is Track for a component known by its type: idx gets its track position, once bound
// only the same one.
func TrackOf(t reflect.Type, idx *int, bound *bool) AccessOpt {
	return func(s *AccessSpec, mi *DefIndex) error {
		at := len(s.CompInfos)
		if err := s.Comp(mi.Intern(t)); err != nil {
			return err
		}
		return bind(t, idx, bound, at)
	}
}

// ReadOnly is opt, tracking a column of t, for a query that only reads it.
func ReadOnly(t reflect.Type, opt AccessOpt) AccessOpt {
	return func(s *AccessSpec, mi *DefIndex) error {
		s.Reads = s.Reads.Set(mi.Intern(t).ID)
		return opt(s, mi)
	}
}

func Exclude[T any]() AccessOpt {
	return func(s *AccessSpec, mi *DefIndex) error {
		compDef := mi.Intern(reflect.TypeFor[T]())
		return s.Exclude(compDef.ID)
	}
}

// Optional registers T as a tracked column that never gates a match — works for a zero-size tag T too, tracked via the archetype mask instead of a column.
func Optional[T any](col *iter.OptArrayRef[T]) AccessOpt {
	return OptionalOf(reflect.TypeFor[T](), &col.Idx, &col.Bound)
}

// OptionalOf is Optional for a component known by its type: idx gets its optional position, once
// bound only the same one.
func OptionalOf(t reflect.Type, idx *int, bound *bool) AccessOpt {
	return func(s *AccessSpec, mi *DefIndex) error {
		at := len(s.OptCompInfos)
		if err := s.OptComp(mi.Intern(t)); err != nil {
			return err
		}
		return bind(t, idx, bound, at)
	}
}

// bind sets a column's position. A column holds one, so binding it at another would make what it
// was bound to first read, and write, another component's values through it.
func bind(t reflect.Type, idx *int, bound *bool, at int) error {
	if *bound && *idx != at {
		return fmt.Errorf("the column of %s is already bound at position %d and cannot be at %d here: declare another column", t, *idx, at)
	}
	*idx, *bound = at, true
	return nil
}
