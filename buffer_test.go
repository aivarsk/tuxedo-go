package tuxedo

import (
	"bytes"
	"testing"
)

func TestNormalizeFlatAndSlices(t *testing.T) {
	f := Normalize(map[string]any{
		"ONE":  int(7),
		"MANY": []any{"a", "b"},
	})
	if len(f["ONE"]) != 1 || f["ONE"][0] != 7 {
		t.Fatalf("ONE = %#v", f["ONE"])
	}
	if len(f["MANY"]) != 2 || f["MANY"][1] != "b" {
		t.Fatalf("MANY = %#v", f["MANY"])
	}
}

func TestFml32RoundTripAllTypes(t *testing.T) {
	in := map[string]any{
		"fld_short":  int16(-12),
		"fld_long":   int64(123456789),
		"fld_char":   byte('x'),
		"fld_float":  float32(1.5),
		"fld_double": float64(-2.25),
		"fld_string": "hello",
		"fld_carray": []byte{1, 2, 0, 255},
		"fld_multi":  []any{int(10), int(20), int(30)},
		"fld_fml32": map[string]any{
			"fld_nested_str": "world",
			"fld_nested_num": []any{int(1), int(2)},
		},
	}
	p, n, err := Pack(in)
	if err != nil {
		t.Fatalf("Pack: %v", err)
	}
	defer freeBuffer(p)

	got, err := Unpack(p, n)
	if err != nil {
		t.Fatalf("Unpack: %v", err)
	}
	out := got.(Fml32)
	if out["fld_short"][0] != int16(-12) {
		t.Errorf("fld_short = %#v", out["fld_short"])
	}
	if out["fld_long"][0] != int64(123456789) {
		t.Errorf("fld_long = %#v", out["fld_long"])
	}
	if out["fld_char"][0] != byte('x') {
		t.Errorf("fld_char = %#v", out["fld_char"])
	}
	if out["fld_float"][0] != float32(1.5) || out["fld_double"][0] != float64(-2.25) {
		t.Errorf("float fields = %#v, %#v", out["fld_float"], out["fld_double"])
	}
	if out["fld_string"][0] != "hello" {
		t.Errorf("fld_string = %#v", out["fld_string"])
	}
	if !bytes.Equal(out["fld_carray"][0].([]byte), []byte{1, 2, 0, 255}) {
		t.Errorf("fld_carray = %#v", out["fld_carray"])
	}
	if len(out["fld_multi"]) != 3 || out["fld_multi"][2] != int64(30) {
		t.Errorf("fld_multi = %#v", out["fld_multi"])
	}
	nested := out["fld_fml32"][0].(Fml32)
	if nested["fld_nested_str"][0] != "world" || len(nested["fld_nested_num"]) != 2 {
		t.Errorf("fld_fml32 = %#v", nested)
	}
}

func TestStringAndCarrayBuffers(t *testing.T) {
	p, n, err := Pack("Hello, world!")
	if err != nil {
		t.Fatal(err)
	}
	defer freeBuffer(p)
	v, err := Unpack(p, n)
	if err != nil || v.(string) != "Hello, world!" {
		t.Fatalf("STRING round trip = %#v, %v", v, err)
	}

	bp, bn, err := Pack([]byte{0, 1, 2})
	if err != nil {
		t.Fatal(err)
	}
	defer freeBuffer(bp)
	bv, err := Unpack(bp, bn)
	if err != nil || !bytes.Equal(bv.([]byte), []byte{0, 1, 2}) {
		t.Fatalf("CARRAY round trip = %#v, %v", bv, err)
	}
}

func TestUnknownFieldFails(t *testing.T) {
	_, _, err := Pack(map[string]any{"NO_SUCH_FIELD_XYZ": 1})
	if err == nil {
		t.Fatal("expected error for unknown field")
	}
}
