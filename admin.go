package tuxedo

/*
#include <stdlib.h>
#include <atmi.h>
#include <tpadm.h>
*/
import "C"

import "unsafe"

// Tpadmcall invokes tpadmcall (offline or .TMIB administration) with
// an FML32 input buffer and returns the FML32 reply buffer.
func Tpadmcall(in any) (Fml32, error) {
	inp, _, err := Pack(in)
	if err != nil {
		return nil, err
	}
	defer freeBuffer(inp)
	outlen := C.long(1024)
	cotype := C.CString("FML32")
	defer freeC(cotype)
	outp := C.tpalloc(cotype, nil, outlen)
	if outp == nil {
		return nil, atmiError()
	}
	defer freeBuffer(outp)

	rc := C.tpadmcall((*C.FBFR32)(unsafe.Pointer(inp)),
		(**C.FBFR32)(unsafe.Pointer(&outp)), 0)
	if rc == -1 {
		return nil, atmiError()
	}
	res, err := Unpack(outp, C.Fused32((*C.FBFR32)(unsafe.Pointer(outp))))
	if err != nil {
		return nil, err
	}
	f, ok := res.(Fml32)
	if !ok {
		return nil, atmiError()
	}
	return f, nil
}
