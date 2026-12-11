package tuxedo

/*
#cgo linux LDFLAGS: -ltux -lbuft -lfml -lfml32 -ltmib -lengine -ldl -lpthread

#include <stdlib.h>
#include <string.h>
#include <atmi.h>
#include "shim.h"

static long tux_get_tpurcode(void) { return tpurcode; }

static int tux_tpinit(const char *usr, const char *clt, const char *pwd,
                      const char *grp, long flags) {
  TPINIT *init = (TPINIT *)tpalloc("TPINIT", NULL, TPINITNEED(0));
  if (init == NULL) return -1;
  if (usr) strncpy(init->usrname, usr, sizeof(init->usrname) - 1);
  if (clt) strncpy(init->cltname, clt, sizeof(init->cltname) - 1);
  if (pwd) strncpy(init->passwd, pwd, sizeof(init->passwd) - 1);
  if (grp) strncpy(init->grpname, grp, sizeof(init->grpname) - 1);
  init->flags = flags;
  int rc = tpinit(init);
  tpfree((char *)init);
  return rc;
}

*/
import "C"

// Service return codes for Tpreturn and Tpcall/Tpgetrply.
const (
	TPFAIL    = 0x00000001
	TPSUCCESS = 0x00000002
	TPEXIT    = 0x08000000
)

// InitConfig carries the optional TPINIT fields; nil uses defaults.
type InitConfig struct {
	Usrname string
	Cltname string
	Passwd  string
	Grpname string
	Flags   int64
}

// Tpinit joins the application.
func Tpinit(cfg *InitConfig) error {
	var usr, clt, pwd, grp *C.char
	if cfg != nil {
		if cfg.Usrname != "" {
			usr = C.CString(cfg.Usrname)
			defer freeC(usr)
		}
		if cfg.Cltname != "" {
			clt = C.CString(cfg.Cltname)
			defer freeC(clt)
		}
		if cfg.Passwd != "" {
			pwd = C.CString(cfg.Passwd)
			defer freeC(pwd)
		}
		if cfg.Grpname != "" {
			grp = C.CString(cfg.Grpname)
			defer freeC(grp)
		}
	}
	var flags C.long
	if cfg != nil {
		flags = C.long(cfg.Flags)
	}
	if C.tux_tpinit(usr, clt, pwd, grp, flags) == -1 {
		return atmiError()
	}
	return nil
}

// Tpterm leaves the application.
func Tpterm() error {
	if C.tpterm() == -1 {
		return atmiError()
	}
	return nil
}

// Tpopen opens the resource manager associated with the server's group.
func Tpopen() error {
	if C.tpopen() == -1 {
		return atmiError()
	}
	return nil
}

// Tpclose closes the resource manager associated with the server's group.
func Tpclose() error {
	if C.tpclose() == -1 {
		return atmiError()
	}
	return nil
}

// Tpbegin starts a transaction. timeout is in seconds (0 = default).
func Tpbegin(timeout uint, flags int64) error {
	if C.tpbegin(C.ulong(timeout), C.long(flags)) == -1 {
		return atmiError()
	}
	return nil
}

// Tpcommit commits the current transaction.
func Tpcommit(flags int64) error {
	if C.tpcommit(C.long(flags)) == -1 {
		return atmiError()
	}
	return nil
}

// Tpabort aborts the current transaction.
func Tpabort(flags int64) error {
	if C.tpabort(C.long(flags)) == -1 {
		return atmiError()
	}
	return nil
}

// Tpgetlev reports whether the caller is in transaction mode (1 or 0).
func Tpgetlev() int {
	return int(C.tpgetlev())
}

// Tpsblktime sets the blocking timeout in seconds (TPBLK_NEXT) or
// milliseconds (TPBLK_NEXT with TPBLK_MILLISEC).
func Tpsblktime(blktime int, flags int64) error {
	if C.tpsblktime(C.int(blktime), C.long(flags)) == -1 {
		return atmiError()
	}
	return nil
}

// Tpgblktime reads the current blocking timeout.
func Tpgblktime(flags int64) (int, error) {
	n := C.tpgblktime(C.long(flags))
	if n == -1 {
		return 0, atmiError()
	}
	return int(n), nil
}

func defaultOutType(data any) string {
	switch data.(type) {
	case string:
		return "STRING"
	case []byte:
		return "CARRAY"
	default:
		return "FML32"
	}
}

// Tpcall invokes svc synchronously and returns (rval, rcode, odata,
// err). rval is TPSUCCESS or TPFAIL, rcode is the service's application
// return code (tpurcode), and odata is the reply buffer. data may be a
// string (STRING), []byte (CARRAY), Fml32, or map[string]any (flat
// FML32). outType optionally overrides the reply buffer type; by
// default it follows the request buffer type, or FML32 when data is
// nil. When the service returns TPFAIL, odata and rcode carry the
// service's reply alongside the TPESVCFAIL error.
func Tpcall(svc string, data any, outType ...string) (rval int, rcode int, odata any, err error) {
	cs := C.CString(svc)
	defer freeC(cs)
	inp, inlen, err := Pack(data)
	if err != nil {
		return TPFAIL, 0, nil, err
	}
	defer freeBuffer(inp)

	otype := defaultOutType(data)
	if len(outType) > 0 && outType[0] != "" {
		otype = outType[0]
	}
	cotype := C.CString(otype)
	defer freeC(cotype)
	outp := C.tux_tpalloc_type(cotype)
	if outp == nil {
		return TPFAIL, 0, nil, atmiError()
	}
	defer freeBuffer(outp)
	outlen := C.long(1024)

	rc := C.tpcall(cs, inp, inlen, &outp, &outlen, 0)
	if rc == -1 && C.tux_get_tperrno() != C.TPESVCFAIL {
		return TPFAIL, 0, nil, atmiError()
	}
	callErr := error(nil)
	rval = TPSUCCESS
	if rc == -1 {
		rval = TPFAIL
		callErr = atmiError()
	}
	rcode = int(C.tux_get_tpurcode())
	odata, err = Unpack(outp, outlen)
	if err != nil {
		return rval, rcode, nil, err
	}
	return rval, rcode, odata, callErr
}

// Tpacall sends an asynchronous request and returns the call descriptor.
func Tpacall(svc string, data any, flags int64) (int, error) {
	cs := C.CString(svc)
	defer freeC(cs)
	inp, inlen, err := Pack(data)
	if err != nil {
		return 0, err
	}
	defer freeBuffer(inp)
	cd := C.tpacall(cs, inp, inlen, C.long(flags))
	if cd == -1 {
		return 0, atmiError()
	}
	return int(cd), nil
}

// Tpgetrply collects the reply for cd, returning the same
// (rval, rcode, odata, err) tuple as Tpcall and updating *cd as the
// platform does. outType defaults to FML32.
func Tpgetrply(cd *int, flags int64, outType ...string) (rval int, rcode int, odata any, err error) {
	otype := "FML32"
	if len(outType) > 0 && outType[0] != "" {
		otype = outType[0]
	}
	cotype := C.CString(otype)
	defer freeC(cotype)
	outp := C.tux_tpalloc_type(cotype)
	if outp == nil {
		return TPFAIL, 0, nil, atmiError()
	}
	defer freeBuffer(outp)
	outlen := C.long(1024)

	ccd := C.int(*cd)
	rc := C.tpgetrply(&ccd, &outp, &outlen, C.long(flags))
	*cd = int(ccd)
	if rc == -1 && C.tux_get_tperrno() != C.TPESVCFAIL {
		return TPFAIL, 0, nil, atmiError()
	}
	callErr := error(nil)
	rval = TPSUCCESS
	if rc == -1 {
		rval = TPFAIL
		callErr = atmiError()
	}
	rcode = int(C.tux_get_tpurcode())
	odata, err = Unpack(outp, outlen)
	if err != nil {
		return rval, rcode, nil, err
	}
	return rval, rcode, odata, callErr
}

// Tpcancel abandons an outstanding asynchronous call.
func Tpcancel(cd int) {
	C.tpcancel(C.int(cd))
}
