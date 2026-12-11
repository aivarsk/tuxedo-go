package tuxedo

/*
#include <stdlib.h>
#include <fml32.h>

static FLDID32 tux_mkfldid(int type, FLDID32 num) { return Fmkfldid32(type, num); }
static FLDID32 tux_fldid(const char *name) { return Fldid32((char *)name); }
*/
import "C"

import "unsafe"

// Fldid32 maps a field name to its FML32 identifier.
func Fldid32(name string) (uint32, error) {
	cname := C.CString(name)
	defer freeC(cname)
	id := C.tux_fldid(cname)
	if id == C.BADFLDID {
		return 0, fmlError()
	}
	return uint32(id), nil
}

// Fname32 maps a field identifier back to its name.
func Fname32(id uint32) (string, error) {
	name := C.Fname32(C.FLDID32(id))
	if name == nil {
		return "", fmlError()
	}
	return C.GoString(name), nil
}

// Fmkfldid32 packs a field type and number into an FML32 identifier.
func Fmkfldid32(fieldType int, num uint32) (uint32, error) {
	id := C.tux_mkfldid(C.int(fieldType), C.FLDID32(num))
	if id == C.BADFLDID {
		return 0, fmlError()
	}
	return uint32(id), nil
}

// Fldtype32 extracts the field type from an identifier.
func Fldtype32(id uint32) int {
	return int(C.Fldtype32(C.FLDID32(id)))
}

// Fldno32 extracts the field number from an identifier.
func Fldno32(id uint32) uint32 {
	return uint32(C.Fldno32(C.FLDID32(id)))
}

// Fboolev32 evaluates a boolean expression over an FML32 buffer.
func Fboolev32(f Fml32, expr string) (int, error) {
	cexpr := C.CString(expr)
	defer freeC(cexpr)
	tree := C.Fboolco32(cexpr)
	if tree == nil {
		return 0, fmlError()
	}
	defer C.free(unsafe.Pointer(tree))
	p, _, err := packFml(f)
	if err != nil {
		return 0, err
	}
	defer freeBuffer(p)
	rc := C.Fboolev32((*C.FBFR32)(unsafe.Pointer(p)), tree)
	if rc == -1 {
		return 0, fmlError()
	}
	return int(rc), nil
}
