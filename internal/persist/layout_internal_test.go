package persist

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"log"
	"reflect"
	"testing"

	"github.com/kjkrol/goke/v3/internal/comp"
	"github.com/kjkrol/goke/v3/internal/ent"
)

type layoutInner struct{ X, Y float32 }

type layoutRich struct {
	N    int
	U    uint
	B    bool
	Name string
	Pos  layoutInner
	_    [4]byte
	Grid [2][3]uint8
	Ways [2]struct {
		To uint16
		At layoutInner
	}
	When   covStamp
	Stamps [3]covStamp
	C      complex64
}

type layoutLevel uint8

type halfMarshal struct{ V int32 }

func (halfMarshal) MarshalBinary() ([]byte, error) { return nil, nil }

type halfUnmarshal struct{ V int32 }

func (*halfUnmarshal) UnmarshalBinary([]byte) error { return nil }

func TestLayoutOf_LeavesInEncodingOrder(t *testing.T) {
	want := layout{
		{Path: "N", What: "int64"},
		{Path: "U", What: "uint64"},
		{Path: "B", What: "bool"},
		{Path: "Name", What: "string"},
		{Path: "Pos.X", What: "float32"},
		{Path: "Pos.Y", What: "float32"},
		{Path: "Grid", What: "[2][3]uint8"},
		{Path: "Ways[2].To", What: "uint16"},
		{Path: "Ways[2].At.X", What: "float32"},
		{Path: "Ways[2].At.Y", What: "float32"},
		{Path: "When", What: "persist.covStamp (MarshalBinary)"},
		{Path: "Stamps", What: "[3]persist.covStamp (MarshalBinary)"},
		{Path: "C", What: "complex64"},
	}
	if got := layoutOf(reflect.TypeFor[layoutRich]()); !reflect.DeepEqual(got, want) {
		t.Errorf("layout\n got %v\nwant %v", got, want)
	}
}

func TestLayoutOf_TheComponentItself(t *testing.T) {
	cases := []struct {
		t    reflect.Type
		want layout
	}{
		{reflect.TypeFor[layoutLevel](), layout{{What: "uint8"}}},
		{reflect.TypeFor[[3]uint8](), layout{{What: "[3]uint8"}}},
		{reflect.TypeFor[covStamp](), layout{{What: "persist.covStamp (MarshalBinary)"}}},
		{reflect.TypeFor[[2]layoutInner](), layout{
			{Path: "[2].X", What: "float32"},
			{Path: "[2].Y", What: "float32"},
		}},
		{reflect.TypeFor[struct{}](), nil},
		{reflect.TypeFor[halfMarshal](), layout{{Path: "V", What: "int32"}}},
		{reflect.TypeFor[halfUnmarshal](), layout{{Path: "V", What: "int32"}}},
	}
	for _, c := range cases {
		if got := layoutOf(c.t); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v: layout %v, want %v", c.t, got, c.want)
		}
	}
}

func TestLeaf_String(t *testing.T) {
	if got := (leaf{Path: "Links", What: "uint8"}).String(); got != "Links uint8" {
		t.Errorf("a field's leaf reads %q", got)
	}
	if got := (leaf{What: "[3]uint8"}).String(); got != "[3]uint8" {
		t.Errorf("the component's own leaf reads %q", got)
	}
}

func TestComponentHeader_CarriesTheLayout(t *testing.T) {
	for _, rt := range []reflect.Type{reflect.TypeFor[layoutRich](), reflect.TypeFor[struct{}]()} {
		h := compHeader{
			Name:   rt.String(),
			Size:   uint32(rt.Size()),
			Align:  uint32(rt.Align()),
			Layout: layoutOf(rt),
		}
		var buf bytes.Buffer
		if err := writeComponentHeader(&buf, h); err != nil {
			t.Fatalf("writeComponentHeader: %v", err)
		}
		got, err := readComponentHeader(&buf)
		if err != nil {
			t.Fatalf("readComponentHeader: %v", err)
		}
		if !reflect.DeepEqual(got, h) {
			t.Errorf("header read back as %+v, want %+v", got, h)
		}
	}
}

// Every case is a component saved as one type and loaded as another of the same name: two types
// declared in two functions are both persist.T.
func TestLoad_RefusesAnotherLayoutByTheFirstFieldThatDiffers(t *testing.T) {
	cases := []struct {
		name        string
		saved, now  reflect.Type
		field       string
		inSave, inT string
		sameSize    bool
	}{
		{
			name:     "a uint8 widened to uint32 in a struct of one size",
			sameSize: true,
			saved: func() reflect.Type {
				type T struct {
					Links  uint8
					Allows uint32
				}
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct {
					Links  uint32
					Allows uint32
				}
				return reflect.TypeFor[T]()
			}(),
			field: "Links", inSave: "Links uint8", inT: "Links uint32",
		},
		{
			name: "a field's type changed at its width",
			saved: func() reflect.Type {
				type T struct{ X int32 }
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct{ X float32 }
				return reflect.TypeFor[T]()
			}(),
			field: "X", inSave: "X int32", inT: "X float32",
		},
		{
			name: "an int narrowed to int32",
			saved: func() reflect.Type {
				type T struct{ N int }
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct{ N int32 }
				return reflect.TypeFor[T]()
			}(),
			field: "N", inSave: "N int64", inT: "N int32",
		},
		{
			name: "a field added at the end",
			saved: func() reflect.Type {
				type T struct{ X, Y float32 }
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct{ X, Y, Z float32 }
				return reflect.TypeFor[T]()
			}(),
			field: "Z", inSave: "", inT: "Z float32",
		},
		{
			name: "a field added before the others",
			saved: func() reflect.Type {
				type T struct{ X, Y float32 }
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct{ W, X, Y float32 }
				return reflect.TypeFor[T]()
			}(),
			field: "W", inSave: "X float32", inT: "W float32",
		},
		{
			name: "a field removed",
			saved: func() reflect.Type {
				type T struct{ X, Y, Z float32 }
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct{ X, Y float32 }
				return reflect.TypeFor[T]()
			}(),
			field: "Z", inSave: "Z float32", inT: "",
		},
		{
			name: "a field renamed",
			saved: func() reflect.Type {
				type T struct{ X, Y float32 }
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct{ X, Height float32 }
				return reflect.TypeFor[T]()
			}(),
			field: "Height", inSave: "Y float32", inT: "Height float32",
		},
		{
			name: "fields moved",
			saved: func() reflect.Type {
				type T struct {
					A uint8
					B uint16
				}
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct {
					B uint16
					A uint8
				}
				return reflect.TypeFor[T]()
			}(),
			field: "B", inSave: "A uint8", inT: "B uint16",
		},
		{
			name: "an array's length changed",
			saved: func() reflect.Type {
				type T struct{ Corners [4]float32 }
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct{ Corners [5]float32 }
				return reflect.TypeFor[T]()
			}(),
			field: "Corners", inSave: "Corners [4]float32", inT: "Corners [5]float32",
		},
		{
			name: "an array of structs' length changed",
			saved: func() reflect.Type {
				type T struct {
					Ways [2]struct {
						To   uint32
						Cost float32
					}
				}
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct {
					Ways [3]struct {
						To   uint32
						Cost float32
					}
				}
				return reflect.TypeFor[T]()
			}(),
			field: "Ways[3].To", inSave: "Ways[2].To uint32", inT: "Ways[3].To uint32",
		},
		{
			name: "a nested struct's field changed",
			saved: func() reflect.Type {
				type T struct{ Pos struct{ X, Y float32 } }
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct {
					Pos struct {
						X float32
						Y float64
					}
				}
				return reflect.TypeFor[T]()
			}(),
			field: "Pos.Y", inSave: "Pos.Y float32", inT: "Pos.Y float64",
		},
		{
			name: "a marshalling field replaced by its number",
			saved: func() reflect.Type {
				type T struct{ When covStamp }
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct{ When int64 }
				return reflect.TypeFor[T]()
			}(),
			field: "When", inSave: "When persist.covStamp (MarshalBinary)", inT: "When int64",
		},
		{
			name: "a tag that grew a field",
			saved: func() reflect.Type {
				type T struct{}
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T struct{ On bool }
				return reflect.TypeFor[T]()
			}(),
			field: "On", inSave: "", inT: "On bool",
		},
		{
			name: "the component itself widened",
			saved: func() reflect.Type {
				type T uint8
				return reflect.TypeFor[T]()
			}(),
			now: func() reflect.Type {
				type T uint16
				return reflect.TypeFor[T]()
			}(),
			field: "", inSave: "uint8", inT: "uint16",
		},
	}
	prev := log.Writer()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(prev) })
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.saved.String() != c.now.String() {
				t.Fatalf("the two types are named %s and %s", c.saved, c.now)
			}
			if c.sameSize && c.saved.Size() != c.now.Size() {
				t.Fatalf("the two types are of %d and %d bytes", c.saved.Size(), c.now.Size())
			}
			var di comp.DefIndex
			di.Init()
			di.Intern(c.saved)
			var m ent.Manager
			m.Init(ent.DefaultConfig(), nil)
			var buf bytes.Buffer
			if err := Save(&buf, &di, &m.AddressBook, &m.ArchCatalog); err != nil {
				t.Fatalf("Save: %v", err)
			}

			var di2 comp.DefIndex
			di2.Init()
			var m2 ent.Manager
			m2.Init(ent.DefaultConfig(), nil)
			registered := false
			req := CompRequest{
				Name: c.now.String(),
				Type: c.now,
				Register: func(*uint32) error {
					registered = true
					return nil
				},
			}
			err := Load(&buf, &di2, &m2.AddressBook, &m2.ArchCatalog, []CompRequest{req})
			var refusal *LayoutError
			if !errors.As(err, &refusal) {
				t.Fatalf("Load: error %v, want a LayoutError", err)
			}
			want := LayoutError{Component: "persist.T", Field: c.field, Saved: c.inSave, Now: c.inT}
			if *refusal != want {
				t.Errorf("refused as %+v, want %+v", *refusal, want)
			}
			if registered {
				t.Error("a refused save registered its component")
			}
		})
	}
}

func TestLayoutError_Error(t *testing.T) {
	cases := []struct {
		e    LayoutError
		want string
	}{
		{
			LayoutError{
				Component: "cell.Floor",
				Field:     "Links",
				Saved:     "Links uint8",
				Now:       "Links uint32",
			},
			`goke: Load: component "cell.Floor" was saved in another layout than its type has ` +
				"now: the save has Links uint8 where the type has Links uint32",
		},
		{
			LayoutError{Component: "a.T", Field: "Z", Now: "Z float32"},
			`goke: Load: component "a.T" was saved in another layout than its type has now: ` +
				"the save has nothing where the type has Z float32",
		},
		{
			LayoutError{Component: "a.T", Field: "Z", Saved: "Z float32"},
			`goke: Load: component "a.T" was saved in another layout than its type has now: ` +
				"the save has Z float32 where the type has nothing",
		},
	}
	for _, c := range cases {
		if got := c.e.Error(); got != c.want {
			t.Errorf("%+v reads\n%q, want\n%q", c.e, got, c.want)
		}
	}
}

func TestLoad_RefusesAFormatOneSave(t *testing.T) {
	var payload bytes.Buffer
	payload.WriteString(Magic)
	_ = writeUint32(&payload, 1)
	var file bytes.Buffer
	gw := gzip.NewWriter(&file)
	_, _ = gw.Write(payload.Bytes())
	_ = gw.Close()

	var di comp.DefIndex
	di.Init()
	var m ent.Manager
	m.Init(ent.DefaultConfig(), nil)
	err := Load(&file, &di, &m.AddressBook, &m.ArchCatalog, nil)
	var format *FormatError
	if !errors.As(err, &format) || *format != (FormatError{Version: 1, Supported: 2}) {
		t.Fatalf("a save of format 1: error %v, want a FormatError of 1 against 2", err)
	}
	want := "goke: Load: the save is of format 1, written before saves carried their components' " +
		"layouts: it cannot be checked against the component types now and is refused " +
		"(this build reads format 2)"
	if err.Error() != want {
		t.Errorf("a save of format 1 refused as\n%q, want\n%q", err, want)
	}
}
