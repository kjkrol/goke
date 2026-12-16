package goke

import (
	"reflect"

	"github.com/kjkrol/goke/v3/internal/comp"
	"github.com/kjkrol/goke/v3/internal/reg"
	"github.com/kjkrol/goke/v3/iter"
)

// Comp gives typed read/write access to a component. Declare one, pass its
// address (&comp) directly to NewFactory/NewQueryBuilder/NewEditorBuilder —
// it binds itself. Use Slice(cursor) in All/Factory-mode, At(cursor) in
// Pick/Seek-mode. It holds one position: binding it at another one, in a
// second query, factory or editor, panics — declare another Comp there.
//
// T must be encodable — recursively a bool, numeric kind, string, struct,
// fixed-size array, or a type implementing encoding.BinaryMarshaler and
// encoding.BinaryUnmarshaler — or RegComp panics.
type Comp[T any] struct {
	col iter.ArrayRef[T]
}

// Slice returns the component slice for the current All-mode chunk or
// Factory batch. Its length equals len(cursor.IDs), so ranging cursor.IDs in
// the inner loop lets the compiler eliminate bounds checks on slice[i] accesses.
func (c *Comp[T]) Slice(cur *Cursor) []T { return c.col.Slice(cur) }

// At returns a pointer to the component for the current Pick/Seek-mode entity.
func (c *Comp[T]) At(cur *Cursor) *T { return c.col.At(cur) }

// Index is the column's track position, as a Column reads it; set as the column is bound.
func (c *Comp[T]) Index() int { return c.col.Idx }

// Trackable is satisfied by *Comp[T], *CompRO[T] and *Column — it lets
// NewQueryBuilder accept components (&comp) directly as tracked data columns.
type Trackable interface {
	// asTrack is unexported so goke's own column types are the only
	// implementers — this is a sealed interface, not an extension point.
	asTrack() Opt
}

// Addable is satisfied by *Comp[T] for any T — it lets NewFactory and
// NewEditorBuilder accept components (&comp) directly as added components.
type Addable interface {
	// asAdd is unexported so *Comp[T] is the only implementer — this is a
	// sealed interface, not an extension point.
	asAdd() EditOpt
}

func (c *Comp[T]) asTrack() Opt      { return comp.Track[T](&c.col) }
func (c *Comp[T]) asAdd() EditOpt    { return comp.Add[T](&c.col) }
func (c *Comp[T]) asLoad() CompToken { return LoadComp[T]() }

// OptComp gives typed read access to a component whose absence never
// excludes an archetype from the query — declare with QueryBuilder.Optional.
// Its position counts among the optional ones; like a Comp, it holds only one.
type OptComp[T any] struct {
	col iter.OptArrayRef[T]
}

// Present reports whether T exists on the current chunk or entity.
func (c *OptComp[T]) Present(cur *Cursor) bool { return c.col.Present(cur) }

// Slice returns T's slice for the current All-mode chunk (data-free values for a zero-size tag T), or nil if absent.
func (c *OptComp[T]) Slice(cur *Cursor) []T { return c.col.Slice(cur) }

// At returns a pointer to T for the current Pick/Seek-mode entity (a data-free value for a zero-size tag T), or nil if absent.
func (c *OptComp[T]) At(cur *Cursor) *T { return c.col.At(cur) }

// Index is the column's optional position, as an OptColumn reads it; set as the column is
// bound.
func (c *OptComp[T]) Index() int { return c.col.Idx }

// OptTrackable is satisfied by *OptComp[T], *OptCompRO[T] and *OptColumn —
// it lets QueryBuilder.Optional accept components (&comp) directly.
type OptTrackable interface {
	// asOptTrack is unexported so goke's own column types are the only
	// implementers — this is a sealed interface, not an extension point.
	asOptTrack() Opt
}

func (c *OptComp[T]) asOptTrack() Opt { return comp.Optional[T](&c.col) }

// SliceRO is a component's values over the current All-mode chunk, to read: At hands out a copy.
type SliceRO[T any] struct {
	s []T
}

// Len equals len(cursor.IDs).
func (s SliceRO[T]) Len() int { return len(s.s) }

// At is the i-th value.
func (s SliceRO[T]) At(i int) T { return s.s[i] }

// CompRO is Comp for a component the query only reads: RunParallel counts it as read, not
// written. It tracks a data column as Comp does, holding one position, but goes to no Factory or
// Editor.
type CompRO[T any] struct {
	col iter.ArrayRef[T]
}

// Slice is the component's values over the current All-mode chunk.
func (c *CompRO[T]) Slice(cur *Cursor) SliceRO[T] { return SliceRO[T]{c.col.Slice(cur)} }

// Get is the value of the current Pick/Seek-mode entity.
func (c *CompRO[T]) Get(cur *Cursor) T { return *c.col.At(cur) }

// Index is the column's track position, as a Column reads it; set as the column is bound.
func (c *CompRO[T]) Index() int { return c.col.Idx }

func (c *CompRO[T]) asTrack() Opt {
	return comp.ReadOnly(reflect.TypeFor[T](), comp.Track[T](&c.col))
}
func (c *CompRO[T]) asLoad() CompToken { return LoadComp[T]() }

// OptCompRO is OptComp for a component the query only reads, as CompRO is for Comp.
type OptCompRO[T any] struct {
	col iter.OptArrayRef[T]
}

// Present reports whether T exists on the current chunk or entity.
func (c *OptCompRO[T]) Present(cur *Cursor) bool { return c.col.Present(cur) }

// Slice is T's values over the current All-mode chunk (data-free values for a zero-size tag T),
// none if absent.
func (c *OptCompRO[T]) Slice(cur *Cursor) SliceRO[T] { return SliceRO[T]{c.col.Slice(cur)} }

// Get is T's value for the current Pick/Seek-mode entity (a data-free value for a zero-size tag
// T), false if absent.
func (c *OptCompRO[T]) Get(cur *Cursor) (T, bool) {
	if p := c.col.At(cur); p != nil {
		return *p, true
	}
	var zero T
	return zero, false
}

// Index is the column's optional position, as an OptColumn reads it; set as the column is
// bound.
func (c *OptCompRO[T]) Index() int { return c.col.Idx }

func (c *OptCompRO[T]) asOptTrack() Opt {
	return comp.ReadOnly(reflect.TypeFor[T](), comp.Optional[T](&c.col))
}

// Loadable is satisfied by *Comp[T], *CompRO[T] and *Column — it lets
// LoadComps accept components (&comp) directly instead of naming their type again.
type Loadable interface {
	// asLoad is unexported so goke's own column types are the only
	// implementers — this is a sealed interface, not an extension point.
	asLoad() CompToken
}

// Remove returns an EditOpt that removes component T from an entity.
func Remove[T any]() EditOpt { return comp.Del[T]() }

// LoadComp declares that a Load call may need to register component type
// T — see [ECS.Load]. The order tokens are passed to Load does not matter.
func LoadComp[T any]() CompToken { return reg.LoadComp[T]() }

// LoadCompOf is LoadComp for a component type known at run time.
func LoadCompOf(t reflect.Type) CompToken { return reg.LoadCompOf(t) }

// ProvidedComps collects LoadComps from every value that implements
// CompProvider, in order — values that don't implement it are skipped.
// Convenience for assembling an ECS.Load call from a mix of systems, e.g.
// ProvidedComps(movementSystem, collisionSystem).
func ProvidedComps(values ...any) []CompToken { return reg.ProvidedComps(values...) }

// LoadComps builds a CompToken per component, taking already-declared
// Comp[T] fields directly (&comp) instead of naming each type again —
// e.g. LoadComps(&m.pos, &m.vel) inside a CompProvider.LoadComps method.
func LoadComps(comps ...Loadable) []CompToken {
	out := make([]CompToken, len(comps))
	for i, c := range comps {
		out[i] = c.asLoad()
	}
	return out
}
