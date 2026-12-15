package goke_test

import (
	"bytes"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kjkrol/goke/v3"
	"github.com/kjkrol/uid"
)

const gcPayloadLen = 64

type gcMark struct{ V uint64 }

// gcPayload is a heap string of one repeated letter, so a reused slot shows.
func gcPayload(n int) string {
	return strings.Repeat(string(rune('a'+n%26)), gcPayloadLen)
}

func gcIntact(s string) bool {
	return len(s) == gcPayloadLen && s[0] != '!' && strings.Count(s, s[:1]) == gcPayloadLen
}

// underGC keeps the GC cycling, and garbage of the payload's size overwriting any slot freed too
// early, till the test ends.
func underGC(t *testing.T) {
	stop := make(chan struct{})
	var wg sync.WaitGroup
	background := func(f func()) {
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					f()
				}
			}
		})
	}
	background(runtime.GC)
	background(func() {
		junk := make([][]byte, 4096)
		for i := range junk {
			junk[i] = bytes.Repeat([]byte{'!'}, gcPayloadLen)
		}
		runtime.KeepAlive(junk)
	})
	t.Cleanup(func() {
		close(stop)
		wg.Wait()
	})
}

// gcWorld is entities of a gcMark or a gcProbeComp, and the queries the moves between them need.
type gcWorld struct {
	ecs                   *goke.ECS
	probe                 goke.Comp[gcProbeComp]
	mark                  goke.Comp[gcMark]
	probeID, markID       goke.CompID
	probes, plain, marked *goke.Query
	probeless             *goke.Query
}

func newGCWorld(t *testing.T, entities int, withProbe bool) *gcWorld {
	w := &gcWorld{ecs: goke.New()}
	w.probeID = w.ecs.RegComp[gcProbeComp]()
	w.markID = w.ecs.RegComp[gcMark]()
	w.ecs.Setup(goke.SystemFn{OnInit: func(si *goke.SysInit) {
		if withProbe {
			factory := si.NewFactory(&w.probe)
			factory.Create(entities)
			for factory.Next() {
				col := w.probe.Slice(&factory.Cursor)
				for i := range col {
					col[i].Name = gcPayload(i)
				}
			}
		} else {
			factory := si.NewFactory(&w.mark)
			factory.Create(entities)
			for factory.Next() {
			}
		}
		w.probes = si.NewQueryBuilder(&w.probe).Build()
		w.plain = si.NewQueryBuilder().Include(goke.Include[gcProbeComp]()).Exclude(goke.Exclude[gcMark]()).Build()
		w.marked = si.NewQueryBuilder().Include(goke.Include[gcMark](), goke.Include[gcProbeComp]()).Build()
		w.probeless = si.NewQueryBuilder().Exclude(goke.Exclude[gcProbeComp]()).Include(goke.Include[gcMark]()).Build()
	}})
	underGC(t)
	return w
}

func (w *gcWorld) check(t *testing.T, tick, want int) {
	t.Helper()
	seen, lost := 0, 0
	w.probes.All()
	for w.probes.Next() {
		for _, c := range w.probe.Slice(w.probes.Cursor()) {
			seen++
			if !gcIntact(c.Name) {
				lost++
			}
		}
	}
	if seen != want || lost != 0 {
		t.Fatalf("tick %d: %d of %d values seen, %d freed while in use", tick, seen, want, lost)
	}
}

func gcTicks(full int) int {
	if testing.Short() {
		return full / 8
	}
	return full
}

// migrate queues e for two thirds of every chunk q walks, so the source is compacted slot by
// slot too.
func migrate(q *goke.Query, e *goke.Editor) goke.SystemFn {
	return goke.SystemFn{OnUpdate: func(cb *goke.CmdBuf, _ time.Duration) {
		q.All()
		for q.Next() {
			buf := q.BeginMigrate(cb)
			for i, id := range q.Cursor().IDs {
				if i%3 != 0 {
					buf.Add(id)
				}
			}
			buf.Commit(e)
		}
	}}
}

// The tests below move components between archetypes while the GC marks: a value reachable only
// from a chunk, or from a command's staged payload, must outlive the move.

func TestGC_StringComponent_SurvivesEditor(t *testing.T) {
	const entities = 20_000
	w := newGCWorld(t, entities, true)
	add := w.plain.NewEditorBuilder(&w.mark).Build()
	del := w.marked.NewEditorBuilder().Remove(goke.Remove[gcMark]()).Build()
	fwd, back := w.ecs.RegSys(migrate(w.plain, add)), w.ecs.RegSys(migrate(w.marked, del))
	w.ecs.SetPlan(func(s goke.RunCtx, d time.Duration) {
		s.Run(fwd, d)
		s.Sync()
		s.Run(back, d)
		s.Sync()
	})
	for tick := range gcTicks(32) {
		w.ecs.Tick(0)
		w.check(t, tick, entities)
	}
}

func TestGC_StringComponent_SurvivesValueEditor(t *testing.T) {
	const entities = 10_000
	w := newGCWorld(t, entities, false)
	vals := w.probeless.NewValueEditorBuilder(&w.probe).Build()
	del := w.marked.NewEditorBuilder().Remove(goke.Remove[gcProbeComp]()).Build()
	fill := w.ecs.RegSys(goke.SystemFn{OnUpdate: func(cb *goke.CmdBuf, _ time.Duration) {
		w.probeless.All()
		for w.probeless.Next() {
			out := cb.AddCompValue(vals, &w.probe, w.probeless.ChunkSnapshot(), w.probeless.Cursor().IDs)
			for i := range out {
				out[i].Name = gcPayload(i)
			}
		}
	}})
	take := w.ecs.RegSys(migrate(w.marked, del))
	var tick int
	w.ecs.SetPlan(func(s goke.RunCtx, d time.Duration) {
		s.Run(fill, d)
		s.Sync()
		w.check(t, tick, entities)
		s.Run(take, d)
		s.Sync()
	})
	for tick = range gcTicks(32) {
		w.ecs.Tick(0)
	}
}

func TestGC_StringComponent_SurvivesSingleCommands(t *testing.T) {
	const entities = 5_000
	w := newGCWorld(t, entities, true)
	var ids []uid.UID64
	w.probes.All()
	for w.probes.Next() {
		ids = append(ids, w.probes.Cursor().IDs...)
	}
	each := func(f func(cb *goke.CmdBuf, i int, id uid.UID64)) goke.Runnable {
		return w.ecs.RegSys(goke.SystemFn{OnUpdate: func(cb *goke.CmdBuf, _ time.Duration) {
			for i, id := range ids {
				f(cb, i, id)
			}
		}})
	}
	add := each(func(cb *goke.CmdBuf, i int, id uid.UID64) {
		cb.AddOne(id, w.markID, gcMark{})
		if i%2 == 0 {
			cb.AddOne(id, w.probeID, gcProbeComp{Name: gcPayload(i)})
		}
	})
	del := each(func(cb *goke.CmdBuf, _ int, id uid.UID64) { cb.RemoveCompOne(id, w.markID) })
	w.ecs.SetPlan(func(s goke.RunCtx, d time.Duration) {
		s.Run(add, d)
		s.Sync()
		s.Run(del, d)
		s.Sync()
	})
	for tick := range gcTicks(16) {
		w.ecs.Tick(0)
		w.check(t, tick, entities)
	}
}
