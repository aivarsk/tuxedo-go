package tuxedo

/*
#include <stdlib.h>
#include <string.h>
#include <atmi.h>
#include <fml32.h>

static int tux_fml_err(void) { return Ferror32; }
static void tux_set_fml_err(int e) { Ferror32 = e; }
static const char *tux_fml_err_str(int e) { return Fstrerror32(e); }
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// Fml32 is the uniform representation of an FML32 buffer: every field
// name maps to the slice of its occurrences. Single values and slices
// are accepted on input through Normalize or directly in Tpcall.
type Fml32 map[string][]any

// Normalize converts a flat map (one value per field, or []any for
// several) into the uniform Fml32 form.
func Normalize(m map[string]any) Fml32 {
	if m == nil {
		return nil
	}
	out := make(Fml32, len(m))
	for k, v := range m {
		if lst, ok := v.([]any); ok {
			out[k] = lst
		} else {
			out[k] = []any{v}
		}
	}
	return out
}

// Buffer is a live typed buffer from Tpalloc; Close frees it.
type Buffer struct {
	Ptr  unsafe.Pointer
	Type string
	Size C.long
}

func (b *Buffer) Close() {
	if b != nil && b.Ptr != nil {
		C.tpfree((*C.char)(b.Ptr))
		b.Ptr = nil
	}
}

// Tpalloc allocates a typed buffer (FML32, STRING, CARRAY, X_OCTET).
func Tpalloc(bufType string) (*Buffer, error) {
	t := C.CString(bufType)
	defer C.free(unsafe.Pointer(t))
	p := C.tpalloc(t, nil, 0)
	if p == nil {
		return nil, atmiError()
	}
	var typ, sub [16]C.char
	n := C.tptypes(p, &typ[0], &sub[0])
	if n < 0 {
		C.tpfree(p)
		return nil, atmiError()
	}
	return &Buffer{Ptr: unsafe.Pointer(p), Type: C.GoString(&typ[0]), Size: C.long(n)}, nil
}

// Pack converts a Go value into a typed buffer allocated with tpalloc.
// STRING maps from string, CARRAY from []byte, FML32 from Fml32 or
// map[string]any. Nil returns a nil buffer with length 0.
func Pack(data any) (*C.char, C.long, error) {
	switch v := data.(type) {
	case nil:
		return nil, 0, nil
	case string:
		t := C.CString("STRING")
		defer C.free(unsafe.Pointer(t))
		cs := C.CString(v)
		defer C.free(unsafe.Pointer(cs))
		n := C.long(len(v) + 1)
		p := C.tpalloc(t, nil, n)
		if p == nil {
			return nil, 0, atmiError()
		}
		C.memcpy(unsafe.Pointer(p), unsafe.Pointer(cs), C.size_t(n))
		return p, n, nil
	case []byte:
		t := C.CString("CARRAY")
		defer C.free(unsafe.Pointer(t))
		n := C.long(len(v))
		p := C.tpalloc(t, nil, n)
		if p == nil {
			return nil, 0, atmiError()
		}
		if n > 0 {
			C.memcpy(unsafe.Pointer(p), unsafe.Pointer(&v[0]), C.size_t(n))
		}
		return p, n, nil
	case Fml32:
		return packFml(v)
	case map[string]any:
		return packFml(Normalize(v))
	default:
		return nil, 0, fmt.Errorf("unsupported buffer type %T", data)
	}
}

// Unpack converts a typed buffer back to Go values: STRING -> string,
// CARRAY/X_OCTET -> []byte, FML32 -> Fml32.
func Unpack(p *C.char, n C.long) (any, error) {
	if p == nil {
		return nil, nil
	}
	var typ, sub [16]C.char
	if C.tptypes(p, &typ[0], &sub[0]) < 0 {
		return nil, atmiError()
	}
	switch C.GoString(&typ[0]) {
	case "STRING":
		return C.GoString(p), nil
	case "CARRAY", "X_OCTET":
		return C.GoBytes(unsafe.Pointer(p), C.int(n)), nil
	case "FML32":
		return unpackFml(p)
	default:
		return nil, fmt.Errorf("unsupported buffer type %s", C.GoString(&typ[0]))
	}
}

func freeBuffer(p *C.char) {
	if p != nil {
		C.tpfree(p)
	}
}

func fmlError() error {
	code := int(C.tux_fml_err())
	msg := C.GoString(C.tux_fml_err_str(C.int(code)))
	return &Error{Kind: "FML32", Code: code, Msg: msg}
}

func packFml(f Fml32) (*C.char, C.long, error) {
	fmlName := C.CString("FML32")
	defer C.free(unsafe.Pointer(fmlName))
	p := C.tpalloc(fmlName, nil, 1024)
	if p == nil {
		return nil, 0, atmiError()
	}
	for name, vals := range f {
		cname := C.CString(name)
		id := C.Fldid32(cname)
		C.free(unsafe.Pointer(cname))
		if id == C.BADFLDID {
			C.tpfree(p)
			return nil, 0, fmlError()
		}
		for _, v := range vals {
			var err error
			p, err = addField(&p, id, v)
			if err != nil {
				C.tpfree(p)
				return nil, 0, err
			}
		}
	}
	n := C.Fused32((*C.FBFR32)(unsafe.Pointer(p)))
	return p, n, nil
}

func addField(p **C.char, id C.FLDID32, v any) (*C.char, error) {
	var val unsafe.Pointer
	var length C.FLDLEN32
	var keep unsafe.Pointer
	defer func() {
		if keep != nil {
			C.free(keep)
		}
	}()

	switch x := v.(type) {
	case int:
		l := C.long(x)
		val = C.malloc(C.size_t(unsafe.Sizeof(l)))
		*(*C.long)(val) = l
		keep = val
	case int64:
		l := C.long(x)
		val = C.malloc(C.size_t(unsafe.Sizeof(l)))
		*(*C.long)(val) = l
		keep = val
	case int16:
		s := C.short(x)
		val = C.malloc(C.size_t(unsafe.Sizeof(s)))
		*(*C.short)(val) = s
		keep = val
	case byte:
		b := C.uchar(x)
		val = C.malloc(1)
		*(*C.uchar)(val) = b
		keep = val
	case float32:
		f := C.float(x)
		val = C.malloc(C.size_t(unsafe.Sizeof(f)))
		*(*C.float)(val) = f
		keep = val
	case float64:
		d := C.double(x)
		val = C.malloc(C.size_t(unsafe.Sizeof(d)))
		*(*C.double)(val) = d
		keep = val
	case string:
		cs := C.CString(x)
		val = unsafe.Pointer(cs)
		length = C.FLDLEN32(len(x) + 1)
		keep = val
	case []byte:
		val = unsafe.Pointer(C.CBytes(x))
		length = C.FLDLEN32(len(x))
		keep = val
	case map[string]any:
		nested, _, err := packFml(Normalize(x))
		if err != nil {
			return *p, err
		}
		defer C.tpfree(nested)
		val = unsafe.Pointer(nested)
		length = C.FLDLEN32(C.Fused32((*C.FBFR32)(unsafe.Pointer(nested))))
	case Fml32:
		nested, _, err := packFml(x)
		if err != nil {
			return *p, err
		}
		defer C.tpfree(nested)
		val = unsafe.Pointer(nested)
		length = C.FLDLEN32(C.Fused32((*C.FBFR32)(unsafe.Pointer(nested))))
	default:
		return *p, fmt.Errorf("unsupported field value %T", v)
	}

	for {
		if C.Fadd32((*C.FBFR32)(unsafe.Pointer(*p)), id, (*C.char)(val), length) == 1 {
			return *p, nil
		}
		if C.tux_fml_err() != C.FNOSPACE {
			return *p, fmlError()
		}
		cur := C.Fsizeof32((*C.FBFR32)(unsafe.Pointer(*p)))
		grown := C.tprealloc(*p, cur*2)
		if grown == nil {
			return *p, fmlError()
		}
		*p = grown
	}
}

func unpackFml(p *C.char) (Fml32, error) {
	out := make(Fml32)
	id := C.FLDID32(C.FIRSTFLDID)
	var occ C.FLDOCC32
	C.tux_set_fml_err(0)
	for C.Fnext32((*C.FBFR32)(unsafe.Pointer(p)), &id, &occ, nil, nil) == 1 {
		cname := C.Fname32(id)
		if cname == nil {
			return nil, fmlError()
		}
		name := C.GoString(cname)
		ftype := int(C.Fldtype32(id))
		v, err := getField(p, id, occ, ftype)
		if err != nil {
			return nil, err
		}
		out[name] = append(out[name], v)
	}
	if C.tux_fml_err() != 0 {
		return nil, fmlError()
	}
	return out, nil
}

func getField(p *C.char, id C.FLDID32, occ C.FLDOCC32, ftype int) (any, error) {
	n := C.FLDLEN32(C.Flen32((*C.FBFR32)(unsafe.Pointer(p)), id, occ))
	if n < 0 {
		return nil, fmlError()
	}
	var val *C.char
	var tmp unsafe.Pointer
	if n > 0 {
		tmp = C.malloc(C.size_t(n))
		val = (*C.char)(tmp)
		defer C.free(tmp)
	}
	var zero C.FLDLEN32
	sz := &n
	if n == 0 {
		sz = &zero
	}
	if C.Fget32((*C.FBFR32)(unsafe.Pointer(p)), id, occ, val, sz) != 1 {
		return nil, fmlError()
	}

	switch ftype {
	case C.FLD_SHORT:
		return int16(*(*C.short)(tmp)), nil
	case C.FLD_LONG:
		return int64(*(*C.long)(tmp)), nil
	case C.FLD_CHAR:
		return byte(*(*C.uchar)(tmp)), nil
	case C.FLD_FLOAT:
		return float32(*(*C.float)(tmp)), nil
	case C.FLD_DOUBLE:
		return float64(*(*C.double)(tmp)), nil
	case C.FLD_STRING:
		if n > 0 {
			n--
		}
		return C.GoStringN(val, C.int(n)), nil
	case C.FLD_CARRAY:
		return C.GoBytes(unsafe.Pointer(val), C.int(n)), nil
	case C.FLD_FML32:
		return unpackFml(val)
	default:
		return nil, fmt.Errorf("unsupported FML32 type %d", ftype)
	}
}
