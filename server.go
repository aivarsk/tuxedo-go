package tuxedo

/*
#include <stdlib.h>
#include "shim.h"
*/
import "C"

import (
	"fmt"
	"reflect"
	"sync"
	"unsafe"
)

// SvcInfo is the input passed to a Go service method.
type SvcInfo struct {
	Name string
	Data any
}

// Tpreturn finishes the current service call with (rval, rcode, data),
// matching tpreturn's return code, application return code, and reply
// buffer. data may be nil, string, []byte, Fml32, or map[string]any.
// It is recorded on the dispatch thread and sent when the service
// method returns; calling it twice in one dispatch is an error.
func Tpreturn(rval, rcode int, data any) error {
	outp, outlen, err := Pack(data)
	if err != nil {
		return err
	}
	if C.tux_go_ret_set(C.int(rval), C.long(rcode), outp, outlen) == -1 {
		return fmt.Errorf("Tpreturn called twice in one service call")
	}
	return nil
}

var (
	serverMu  sync.RWMutex
	serverObj any
)

// Run boots the Tuxedo server with the given service object and CLOPT
// arguments. Optional lifecycle methods on server:
//
//	Tpsvrinit(args []string) int
//	Tpsvrdone()
//
// Service methods are looked up by service name and call Tpreturn:
//
//	SVCNAME(info *tuxedo.SvcInfo)
func Run(server any, args []string) error {
	if server == nil {
		return fmt.Errorf("nil server")
	}
	serverMu.Lock()
	serverObj = server
	serverMu.Unlock()
	defer func() {
		serverMu.Lock()
		serverObj = nil
		serverMu.Unlock()
	}()

	argv := make([]*C.char, len(args)+1)
	for i, a := range args {
		argv[i] = C.CString(a)
		defer freeC(argv[i])
	}
	rc := C.tux_run_server(C.int(len(args)), (**C.char)(unsafe.Pointer(&argv[0])))
	if rc != 0 {
		return atmiError()
	}
	return nil
}

// Tpadvertise advertises a service on the current server. Called from
// Tpsvrinit or tpadvertise blocks inside a service.
func Tpadvertise(name string) error {
	cname := C.CString(name)
	defer freeC(cname)
	C.tux_clear_tperrno()
	if C.tux_advertise(cname) == -1 {
		return atmiError()
	}
	return nil
}

// Tpadvertisex advertises a service with TPSECONDARYRQ or TPUNIQUE.
func Tpadvertisex(name string, flags int64) error {
	cname := C.CString(name)
	defer freeC(cname)
	C.tux_clear_tperrno()
	if C.tux_advertisex(cname, C.long(flags)) == -1 {
		return atmiError()
	}
	return nil
}

// Tpunadvertise withdraws a service advertisement.
func Tpunadvertise(name string) error {
	cname := C.CString(name)
	defer freeC(cname)
	C.tux_clear_tperrno()
	if C.tux_unadvertise(cname) == -1 {
		return atmiError()
	}
	return nil
}

func cArgvToStrings(argc C.int, argv **C.char) []string {
	out := make([]string, int(argc))
	for i := 0; i < int(argc); i++ {
		ptr := (**C.char)(unsafe.Pointer(uintptr(unsafe.Pointer(argv)) + uintptr(i)*unsafe.Sizeof(uintptr(0))))
		out[i] = C.GoString(*ptr)
	}
	return out
}

//export tuxGoSvrinit
func tuxGoSvrinit(argc C.int, argv **C.char) C.int {
	serverMu.RLock()
	srv := serverObj
	serverMu.RUnlock()
	if m, ok := srv.(interface{ Tpsvrinit([]string) int }); ok {
		return C.int(m.Tpsvrinit(cArgvToStrings(argc, argv)))
	}
	return 0
}

//export tuxGoSvrdone
func tuxGoSvrdone() {
	serverMu.RLock()
	srv := serverObj
	serverMu.RUnlock()
	if m, ok := srv.(interface{ Tpsvrdone() }); ok {
		m.Tpsvrdone()
	}
}

//export tuxGoSvc
func tuxGoSvc(raw *C.TPSVCINFO) {
	C.tux_go_ret_begin()
	name := C.GoString(&raw.name[0])
	data, err := Unpack(raw.data, raw.len)
	if err != nil {
		C.tux_return(C.TPFAIL, 0, nil, 0, raw)
		return
	}
	serverMu.RLock()
	srv := serverObj
	serverMu.RUnlock()
	if srv != nil {
		method := reflect.ValueOf(srv).MethodByName(name)
		if method.IsValid() && method.Type().NumIn() == 1 {
			method.Call([]reflect.Value{reflect.ValueOf(&SvcInfo{Name: name, Data: data})})
		}
	}
	var rcode C.int
	var appret C.long
	var outp *C.char
	var outlen C.long
	if C.tux_go_ret_take(&rcode, &appret, &outp, &outlen) == 0 {
		rcode = C.TPFAIL
	}
	C.tux_return(rcode, appret, outp, outlen, raw)
}
