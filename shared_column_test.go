package goke_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/kjkrol/goke/v3"
)

// buildPanic is the panic of build run in an ECS's Setup, "" if it returns.
func buildPanic(build func(si *goke.SysInit)) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint(r)
		}
	}()
	goke.New().Setup(goke.SystemFn{OnInit: build})
	return ""
}

func TestColumn_PanicsWhenBoundAtASecondPosition(t *testing.T) {
	pos, vel := reflect.TypeFor[Position](), reflect.TypeFor[Velocity]()
	for name, build := range map[string]func(si *goke.SysInit){
		"Comp in two queries": func(si *goke.SysInit) {
			var p goke.Comp[Position]
			var v goke.Comp[Velocity]
			si.NewQueryBuilder(&p, &v).Build()
			si.NewQueryBuilder(&v).Build()
		},
		"OptComp in two queries": func(si *goke.SysInit) {
			var p goke.OptComp[Position]
			var v goke.OptComp[Velocity]
			si.NewQueryBuilder().Optional(&p, &v).Build()
			si.NewQueryBuilder().Optional(&v).Build()
		},
		"Comp in a factory and a query": func(si *goke.SysInit) {
			var p goke.Comp[Position]
			var v goke.Comp[Velocity]
			si.NewFactory(&p, &v)
			si.NewQueryBuilder(&v).Build()
		},
		"Comp in a query and an editor": func(si *goke.SysInit) {
			var p goke.Comp[Position]
			var v goke.Comp[Velocity]
			si.NewQueryBuilder(&p, &v).Build()
			si.NewQueryBuilder().Build().NewEditorBuilder(&v).Build()
		},
		"Column in two queries": func(si *goke.SysInit) {
			p, v := goke.NewColumn(pos), goke.NewColumn(vel)
			si.NewQueryBuilder(p, v).Build()
			si.NewQueryBuilder(v).Build()
		},
		"OptColumn in two queries": func(si *goke.SysInit) {
			p, v := goke.NewOptColumn(pos), goke.NewOptColumn(vel)
			si.NewQueryBuilder().Optional(p, v).Build()
			si.NewQueryBuilder().Optional(v).Build()
		},
		"CompRO in two queries": func(si *goke.SysInit) {
			var p goke.CompRO[Position]
			var v goke.CompRO[Velocity]
			si.NewQueryBuilder(&p, &v).Build()
			si.NewQueryBuilder(&v).Build()
		},
		"OptCompRO in two queries": func(si *goke.SysInit) {
			var p goke.OptCompRO[Position]
			var v goke.OptCompRO[Velocity]
			si.NewQueryBuilder().Optional(&p, &v).Build()
			si.NewQueryBuilder().Optional(&v).Build()
		},
		"read-only Column in two queries": func(si *goke.SysInit) {
			p, v := goke.NewColumnRO(pos), goke.NewColumnRO(vel)
			si.NewQueryBuilder(p, v).Build()
			si.NewQueryBuilder(v).Build()
		},
	} {
		msg := buildPanic(build)
		if !strings.Contains(msg, "Velocity is already bound at position 1 and cannot be at 0") {
			t.Errorf("%s: got panic %q", name, msg)
		}
	}
}

func TestColumn_IsSharedAtTheSamePosition(t *testing.T) {
	msg := buildPanic(func(si *goke.SysInit) {
		var p goke.Comp[Position]
		var v goke.Comp[Velocity]
		var d, d2 goke.OptComp[Discount]
		f := si.NewFactory(&p, &v)
		f.Create(1)
		for f.Next() {
			p.Slice(&f.Cursor)[0] = Position{X: 1}
			v.Slice(&f.Cursor)[0] = Velocity{VX: 2}
		}
		both := si.NewQueryBuilder(&p, &v).Optional(&d).Build()
		one := si.NewQueryBuilder(&p).Optional(&d).Build()
		_ = si.NewQueryBuilder(&p).Optional(&d2).Build()
		for both.All(); both.Next(); {
			if got := v.Slice(both.Cursor())[0]; got.VX != 2 || d.Present(both.Cursor()) {
				t.Errorf("read %v, Discount present %v", got, d.Present(both.Cursor()))
			}
		}
		for one.All(); one.Next(); {
			if got := p.Slice(one.Cursor())[0]; got.X != 1 {
				t.Errorf("read %v", got)
			}
		}
	})
	if msg != "" {
		t.Errorf("unexpected panic: %s", msg)
	}
}
