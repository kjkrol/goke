package persist_test

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"unsafe"

	"github.com/kjkrol/goke/v3/internal/comp"
	"github.com/kjkrol/goke/v3/internal/persist"
)

func roundTrip[T any](t *testing.T, value T) T {
	t.Helper()
	var buf bytes.Buffer
	if err := persist.EncodeValue(&buf, reflect.TypeFor[T](), unsafe.Pointer(&value)); err != nil {
		t.Fatalf("EncodeValue: %v", err)
	}
	var out T
	if err := persist.DecodeValue(&buf, reflect.TypeFor[T](), unsafe.Pointer(&out)); err != nil {
		t.Fatalf("DecodeValue: %v", err)
	}
	return out
}

func TestValue_RoundTrip_Bool(t *testing.T) {
	for _, v := range []bool{true, false} {
		if got := roundTrip(t, v); got != v {
			t.Errorf("bool %v: got %v", v, got)
		}
	}
}

func TestValue_RoundTrip_Integers(t *testing.T) {
	if got := roundTrip(t, int8(-128)); got != -128 {
		t.Errorf("int8: got %v", got)
	}
	if got := roundTrip(t, int16(-32768)); got != -32768 {
		t.Errorf("int16: got %v", got)
	}
	if got := roundTrip(t, int32(-1<<30)); got != -1<<30 {
		t.Errorf("int32: got %v", got)
	}
	if got := roundTrip(t, int64(-1<<62)); got != -1<<62 {
		t.Errorf("int64: got %v", got)
	}
	if got := roundTrip(t, int(-12345)); got != -12345 {
		t.Errorf("int: got %v", got)
	}
	if got := roundTrip(t, uint8(255)); got != 255 {
		t.Errorf("uint8: got %v", got)
	}
	if got := roundTrip(t, uint16(65535)); got != 65535 {
		t.Errorf("uint16: got %v", got)
	}
	if got := roundTrip(t, uint32(1<<31)); got != 1<<31 {
		t.Errorf("uint32: got %v", got)
	}
	if got := roundTrip(t, uint64(1<<63)); got != 1<<63 {
		t.Errorf("uint64: got %v", got)
	}
	if got := roundTrip(t, uint(999999)); got != 999999 {
		t.Errorf("uint: got %v", got)
	}
}

func TestValue_RoundTrip_Floats(t *testing.T) {
	if got := roundTrip(t, float32(-3.5)); got != -3.5 {
		t.Errorf("float32: got %v", got)
	}
	if got := roundTrip(t, float64(2.71828182845)); got != 2.71828182845 {
		t.Errorf("float64: got %v", got)
	}
}

func TestValue_RoundTrip_Complex(t *testing.T) {
	if got := roundTrip(t, complex64(1.5-2.5i)); got != complex64(1.5-2.5i) {
		t.Errorf("complex64: got %v", got)
	}
	if got := roundTrip(t, complex128(3.14+2.71i)); got != complex128(3.14+2.71i) {
		t.Errorf("complex128: got %v", got)
	}
}

func TestValue_RoundTrip_String(t *testing.T) {
	for _, s := range []string{"", "hello", "zółw zółc plź niebieski", string(make([]byte, 5000))} {
		if got := roundTrip(t, s); got != s {
			t.Errorf("string %q: got %q", s, got)
		}
	}
}

type roundTripStruct struct {
	Name  string
	X, Y  float32
	Count int32
	Tags  [3]uint8
}

func TestValue_RoundTrip_NestedStruct(t *testing.T) {
	v := roundTripStruct{Name: "order-1", X: 1.5, Y: -2.5, Count: 7, Tags: [3]uint8{1, 2, 3}}
	got := roundTrip(t, v)
	if got != v {
		t.Errorf("struct: got %+v, want %+v", got, v)
	}
}

// marshaledPoint implements encoding.BinaryMarshaler/BinaryUnmarshaler and
// deliberately carries an unexported pointer field — a correct
// implementation never inspects it directly, only through the interface.
type marshaledPoint struct {
	x, y int32
}

func (p marshaledPoint) MarshalBinary() ([]byte, error) {
	return fmt.Appendf(nil, "%d,%d", p.x, p.y), nil
}

func (p *marshaledPoint) UnmarshalBinary(data []byte) error {
	_, err := fmt.Sscanf(string(data), "%d,%d", &p.x, &p.y)
	return err
}

func TestValue_RoundTrip_BinaryMarshaler(t *testing.T) {
	v := marshaledPoint{x: 10, y: -20}
	got := roundTrip(t, v)
	if got != v {
		t.Errorf("marshaledPoint: got %+v, want %+v", got, v)
	}
}

type withMarshaledField struct {
	Tag   marshaledPoint
	Extra int64
}

func TestValue_RoundTrip_StructWithMarshaledField(t *testing.T) {
	v := withMarshaledField{Tag: marshaledPoint{x: 1, y: 2}, Extra: 42}
	got := roundTrip(t, v)
	if got != v {
		t.Errorf("withMarshaledField: got %+v, want %+v", got, v)
	}
}

func TestValue_BothCodecMethodsWriteOneOpaqueValue(t *testing.T) {
	v := marshaledPoint{x: 1, y: 2}
	var buf bytes.Buffer
	err := persist.EncodeValue(&buf, reflect.TypeFor[marshaledPoint](), unsafe.Pointer(&v))
	if err != nil {
		t.Fatalf("EncodeValue: %v", err)
	}
	if want := append([]byte{0, 0, 0, 3}, "1,2"...); !bytes.Equal(buf.Bytes(), want) {
		t.Errorf("marshaledPoint written as % x, want its MarshalBinary's % x", buf.Bytes(), want)
	}
}

// marshalsOnly has MarshalBinary alone and unmarshalsOnly UnmarshalBinary alone: the
// registration takes neither as one opaque value, so neither do the encoder and the decoder.
type marshalsOnly struct{ V int32 }

func (marshalsOnly) MarshalBinary() ([]byte, error) { return []byte("opaque"), nil }

type unmarshalsOnly struct{ V int32 }

func (*unmarshalsOnly) UnmarshalBinary([]byte) error { return errors.New("read as opaque") }

func goesByItsFields[T comparable](t *testing.T, v T) {
	t.Helper()
	if err := comp.ValidateEncodable(reflect.TypeFor[T]()); err != nil {
		t.Fatalf("%T refused at registration: %v", v, err)
	}
	var buf bytes.Buffer
	if err := persist.EncodeValue(&buf, reflect.TypeFor[T](), unsafe.Pointer(&v)); err != nil {
		t.Fatalf("EncodeValue: %v", err)
	}
	if buf.Len() != 4 {
		t.Errorf("%T written in %d bytes, want its field's 4", v, buf.Len())
	}
	var out T
	if err := persist.DecodeValue(&buf, reflect.TypeFor[T](), unsafe.Pointer(&out)); err != nil {
		t.Fatalf("DecodeValue: %v", err)
	}
	if out != v {
		t.Errorf("%T read back as %+v, want %+v", v, out, v)
	}
}

func TestValue_OneCodecMethodAloneGoesByItsFields(t *testing.T) {
	goesByItsFields(t, marshalsOnly{V: -7})
	goesByItsFields(t, unmarshalsOnly{V: 9})
}

// EncodeValue/DecodeValue trust comp.ValidateEncodable to have already
// rejected an unencodable kind at RegComp — reaching the encoder/decoder
// with one anyway (a defensive, "should never happen" scenario) panics
// rather than silently producing garbage.
func TestValue_PanicsOnUnencodableKind(t *testing.T) {
	type hasSlice struct{ V []int }
	var v hasSlice

	t.Run("encode", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("expected EncodeValue to panic on an unencodable kind")
			}
		}()
		var buf bytes.Buffer
		_ = persist.EncodeValue(&buf, reflect.TypeFor[hasSlice](), unsafe.Pointer(&v))
	})

	t.Run("decode", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("expected DecodeValue to panic on an unencodable kind")
			}
		}()
		r := bytes.NewReader(nil)
		_ = persist.DecodeValue(r, reflect.TypeFor[hasSlice](), unsafe.Pointer(&v))
	})
}
