package bench_test

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/kjkrol/goke/v3"
)

// wide is one of eight component types of the same size: K tells them apart.
type wide[K, V any] struct{ V V }

type (
	k1 struct{}
	k2 struct{}
	k3 struct{}
	k4 struct{}
	k5 struct{}
	k6 struct{}
	k7 struct{}
	k8 struct{}
)

type wideComps[V any] struct {
	c1 goke.Comp[wide[k1, V]]
	c2 goke.Comp[wide[k2, V]]
	c3 goke.Comp[wide[k3, V]]
	c4 goke.Comp[wide[k4, V]]
	c5 goke.Comp[wide[k5, V]]
	c6 goke.Comp[wide[k6, V]]
	c7 goke.Comp[wide[k7, V]]
	c8 goke.Comp[wide[k8, V]]
}

func (w *wideComps[V]) spawner(si *goke.SysInit) func(count int) {
	factory := si.NewFactory(&w.c1, &w.c2, &w.c3, &w.c4, &w.c5, &w.c6, &w.c7, &w.c8)
	return func(count int) {
		factory.Create(count)
		for factory.Next() {
		}
	}
}

// Benchmark_Wide_Remover_Remove is Benchmark_Remover_Remove over entities of eight components of
// 32 to 256 bytes each.
func Benchmark_Wide_Remover_Remove(b *testing.B) {
	removeWide[[4]uint64](b)
	removeWide[[8]uint64](b)
	removeWide[[16]uint64](b)
	removeWide[[32]uint64](b)
}

// Benchmark_Wide_Editor_Del is Benchmark_Editor_Del over the same entities, one component of the
// eight removed.
func Benchmark_Wide_Editor_Del(b *testing.B) {
	delWide[[4]uint64](b)
	delWide[[8]uint64](b)
	delWide[[16]uint64](b)
	delWide[[32]uint64](b)
}

func wideName[V any]() string {
	return fmt.Sprintf("pop=%d/subset=%d/entity=%dB", entitiesNumber, filterSubsetSize, 8*unsafe.Sizeof(*new(V)))
}

func removeWide[V any](b *testing.B) {
	ecs := goke.New()
	runRemoverLeaf(b, ecs, wideName[V](), filterSubsetSize, func() (*goke.Query, func()) {
		var w wideComps[V]
		var q *goke.Query
		var spawn func(int)
		ecs.Setup(goke.SystemFn{OnInit: func(si *goke.SysInit) {
			spawn = w.spawner(si)
			spawn(entitiesNumber)
			q = si.NewQueryBuilder().Include(goke.Include[wide[k1, V]]()).Build()
		}})
		return q, func() { spawn(filterSubsetSize) }
	})
}

func delWide[V any](b *testing.B) {
	ecs := goke.New()
	runEditorLeaf(b, ecs, wideName[V](), filterSubsetSize, func() (*goke.Query, *goke.Editor, goke.Runnable) {
		var w wideComps[V]
		var migrateQ, restoreQ *goke.Query
		var fwd, rev *goke.Editor
		ecs.Setup(goke.SystemFn{OnInit: func(si *goke.SysInit) {
			w.spawner(si)(entitiesNumber)
			migrateQ = si.NewQueryBuilder().Include(goke.Include[wide[k1, V]]()).Build()
			restoreQ = si.NewQueryBuilder().Include(goke.Include[wide[k2, V]]()).Exclude(goke.Exclude[wide[k1, V]]()).Build()
			fwd = migrateQ.NewEditorBuilder().Remove(goke.Remove[wide[k1, V]]()).Build()
			rev = restoreQ.NewEditorBuilder(&w.c1).Build()
		}})
		return migrateQ, fwd, ecs.RegSys(enqueueAll(restoreQ, rev))
	})
}

// Benchmark_Strings_Remover_Remove is Benchmark_Wide_Remover_Remove with eight strings: values the
// GC follows, copied and cleared through its write barriers.
func Benchmark_Strings_Remover_Remove(b *testing.B) { removeWide[string](b) }

// Benchmark_Strings_Editor_Del is Benchmark_Wide_Editor_Del with eight strings.
func Benchmark_Strings_Editor_Del(b *testing.B) { delWide[string](b) }
