package goke_test

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/kjkrol/goke/v3"
	"github.com/kjkrol/uid"
)

// A removed entity is found by neither Seek nor SeekH, also once its ID's slot is another's, and
// the Cursor stays where it stood.
func TestSeek_DeadEntityIsNotFound(t *testing.T) {
	for _, tracked := range []bool{true, false} {
		ecs := goke.New()
		var pos goke.Comp[Position]
		var ids []uid.UID64
		var query, all *goke.Query
		var factory *goke.Factory
		var remover *goke.Remover
		ecs.Setup(goke.SystemFn{OnInit: func(si *goke.SysInit) {
			factory = si.NewFactory(&pos)
			factory.Create(3)
			factory.Next()
			ids = append(ids, factory.IDs...)
			pos.Slice(&factory.Cursor)[0].X = 7
			all = si.NewQueryBuilder(&pos).Build()
			remover = si.Remover()
			if tracked {
				query = si.NewQueryBuilder(&pos).Build()
			} else {
				query = si.NewQueryBuilder().Build()
			}
		}})
		kept, dead := ids[0], ids[2]
		if query.SeekH(kept) {
			t.Error("SeekH finds an entity before any Seek")
		}
		if !query.Seek(dead) || !query.SeekH(dead) || !query.SeekH(kept) {
			t.Fatal("a live entity is not found")
		}

		sys := ecs.RegSys(goke.SystemFn{OnUpdate: func(cb *goke.CmdBuf, _ time.Duration) {
			all.Pick([]uid.UID64{dead})
			for all.Next() {
				buf := all.BeginMigrate(cb)
				buf.Add(dead)
				buf.Commit(remover)
			}
		}})
		ecs.SetPlan(func(ctx goke.RunCtx, d time.Duration) {
			ctx.Run(sys, d)
			_ = ctx.Sync()
		})
		ecs.Tick(0)

		check := func(when string) {
			t.Helper()
			at := *query.Cursor()
			if query.SeekH(dead) {
				t.Errorf("tracked %v, %s: SeekH finds the dead entity", tracked, when)
			}
			if query.Seek(dead) {
				t.Errorf("tracked %v, %s: Seek finds the dead entity", tracked, when)
			}
			if now := query.Cursor(); now.Base != at.Base || now.Slot != at.Slot {
				t.Errorf("tracked %v, %s: the Cursor moved", tracked, when)
			}
			if tracked && pos.At(query.Cursor()).X != 7 {
				t.Errorf("%s: the Cursor reads another entity", when)
			}
		}
		check("removed")
		factory.Create(1)
		factory.Next()
		if reused := factory.IDs[0]; uint32(reused) != uint32(dead) || reused == dead {
			t.Fatalf("%v does not reuse the slot of %v", reused, dead)
		}
		check("its slot reused")
	}
}

// SeekH is fast for being inlined, which the compiler drops silently past its budget.
func TestSeekH_Inlines(t *testing.T) {
	out, err := exec.Command("go", "build", "-gcflags=-m", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if !strings.Contains(string(out), "can inline (*Query).SeekH") {
		t.Error("(*Query).SeekH no longer inlines")
	}
}
