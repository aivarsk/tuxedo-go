package tuxedo

/*
#include <stdlib.h>
#include <atmi.h>
#include <fml32.h>

static int tux_last_atmi_err(void) { return tperrno; }
static const char *tux_atmi_err_str(int e) { return tpstrerror(e); }
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// Error is an ATMI or FML32 failure with the platform error code.
type Error struct {
	Kind string // "XATMI" or "FML32"
	Code int
	Msg  string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s %d: %s", e.Kind, e.Code, e.Msg)
}

func atmiError() error {
	code := int(C.tux_last_atmi_err())
	msg := C.GoString(C.tux_atmi_err_str(C.int(code)))
	return &Error{Kind: "XATMI", Code: code, Msg: msg}
}

func freeC(p *C.char) {
	if p != nil {
		C.free(unsafe.Pointer(p))
	}
}
