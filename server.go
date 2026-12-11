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

// Reply is the result of a Go service method. Rcode is TPSUCCESS,
// TPFAIL, or TPEXIT; AppRet is the application return code; Data may be
// nil, string, []byte, Fml32, or map[string]any.
type Reply struct {
	Data   any
	Rcode  int32
	AppRet int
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
// Service methods are looked up by service name:
//
//	SVCNAME(info *tuxedo.SvcInfo) tuxedo.Reply
//	SVCNAME(info *tuxedo.SvcInfo) (any, int32, int)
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
	name := C.GoString(&raw.name[0])
	data, err := Unpack(raw.data, raw.len)
	if err != nil {
		C.tux_return(C.TPFAIL, 0, nil, 0, raw)
		return
	}
	reply := Reply{Rcode: C.TPFAIL}
	serverMu.RLock()
	srv := serverObj
	serverMu.RUnlock()
	if srv != nil {
		method := reflect.ValueOf(srv).MethodByName(name)
		if method.IsValid() {
			mt := method.Type()
			if mt.NumIn() == 1 && mt.NumOut() >= 1 && mt.NumOut() <= 3 {
				res := method.Call([]reflect.Value{reflect.ValueOf(&SvcInfo{Name: name, Data: data})})
				reply = decodeReply(res)
			}
		}
	}
	outp, outlen, err := Pack(reply.Data)
	if err != nil {
		outp, outlen = nil, 0
		reply.Rcode = C.TPFAIL
	}
	C.tux_return(C.int(reply.Rcode), C.long(reply.AppRet), outp, outlen, raw)
}

func decodeReply(res []reflect.Value) Reply {
	if len(res) == 1 {
		if r, ok := res[0].Interface().(Reply); ok {
			return r
		}
	}
	out := Reply{Rcode: C.TPFAIL}
	if len(res) >= 1 {
		out.Data = res[0].Interface()
	}
	if len(res) >= 2 {
		out.Rcode = int32(res[1].Int())
	}
	if len(res) == 3 {
		out.AppRet = int(res[2].Int())
	}
	return out
}
