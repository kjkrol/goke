package persist

import (
	"fmt"
	"io"
	"reflect"
	"strconv"

	"github.com/kjkrol/goke/v3/internal/comp"
)

// leaf is one value the encoder writes for a component: its field's path in the type ("" for the
// component itself, "Pos.X", "Corners[4].X") and what is written there ("uint8", "[3]int64",
// "time.Time (MarshalBinary)").
type leaf struct {
	Path string
	What string
}

// String is the leaf as Go declares it: "Links uint8", the type alone for the component itself.
func (l leaf) String() string {
	if l.Path == "" {
		return l.What
	}
	return l.Path + " " + l.What
}

// layout is a component type's leaves in the order the encoder writes them.
type layout []leaf

// layoutOf is t's layout as encodeValue writes a value of it: a struct by its fields but blank
// ones, an array by its length over its element's layout, int and uint as the 64 bits written, a
// type marshalling and unmarshalling itself as one leaf named by its type.
func layoutOf(t reflect.Type) layout {
	var l layout
	l.add(t, "", "")
	return l
}

// add appends t's leaves; dims are the array lengths over t since the last field, written before
// what a leaf holds.
func (l *layout) add(t reflect.Type, path, dims string) {
	if comp.ImplementsBinaryCodec(t) {
		*l = append(*l, leaf{Path: path, What: dims + t.String() + " (MarshalBinary)"})
		return
	}
	switch t.Kind() {
	case reflect.Array:
		l.add(t.Elem(), path, dims+"["+strconv.Itoa(t.Len())+"]")
	case reflect.Struct:
		for i := range t.NumField() {
			f := t.Field(i)
			if f.Name == "_" {
				continue
			}
			field := f.Name
			if path+dims != "" {
				field = path + dims + "." + f.Name
			}
			l.add(f.Type, field, "")
		}
	case reflect.Int:
		*l = append(*l, leaf{Path: path, What: dims + "int64"})
	case reflect.Uint:
		*l = append(*l, leaf{Path: path, What: dims + "uint64"})
	default:
		*l = append(*l, leaf{Path: path, What: dims + t.Kind().String()})
	}
}

// against is the refusal of a save holding component name in layout l while its type has now,
// nil where they are the same.
func (l layout) against(name string, now layout) error {
	for i := range max(len(l), len(now)) {
		if i < len(l) && i < len(now) && l[i] == now[i] {
			continue
		}
		e := &LayoutError{Component: name}
		if i < len(l) {
			e.Field, e.Saved = l[i].Path, l[i].String()
		}
		if i < len(now) {
			e.Field, e.Now = now[i].Path, now[i].String()
		}
		return e
	}
	return nil
}

func writeLayout(w io.Writer, l layout) error {
	if err := writeUint32(w, uint32(len(l))); err != nil {
		return err
	}
	for _, f := range l {
		if err := writeBytes(w, []byte(f.Path)); err != nil {
			return err
		}
		if err := writeBytes(w, []byte(f.What)); err != nil {
			return err
		}
	}
	return nil
}

func readLayout(r io.Reader) (layout, error) {
	n, err := readUint32(r)
	if err != nil {
		return nil, err
	}
	// Grown leaf by leaf: a count a corrupt file makes huge ends at its end, not in one allocation.
	var l layout
	for range n {
		path, err := readBytes(r)
		if err != nil {
			return nil, err
		}
		what, err := readBytes(r)
		if err != nil {
			return nil, err
		}
		l = append(l, leaf{Path: string(path), What: string(what)})
	}
	return l, nil
}

// LayoutError refuses a save holding a component in another layout than its type has now: the
// component, the path of the first field that differs and what the save and the type hold there.
type LayoutError struct {
	Component string // the component type's name
	Field     string // the field's path in the type, in the save where the type has none there
	Saved     string // what the save holds there ("Links uint8"), "" where it holds nothing
	Now       string // what the type holds there ("Links uint32"), "" where it holds nothing
}

func (e *LayoutError) Error() string {
	return fmt.Sprintf(
		"goke: Load: component %q was saved in another layout than its type has now: "+
			"the save has %s where the type has %s",
		e.Component, orNothing(e.Saved), orNothing(e.Now))
}

func orNothing(s string) string {
	if s == "" {
		return "nothing"
	}
	return s
}
