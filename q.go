package tuxedo

/*
#include <stdlib.h>
#include <string.h>
#include <atmi.h>
#include "shim.h"

static void tux_qctl_init(TPQCTL *ctl, long flags, long deq_time,
                          long priority, const char *corrid,
                          const char *replyq, const char *failureq,
                          long urcode, long delivery_qos, long reply_qos,
                          long exp_time) {
  memset(ctl, 0, sizeof(*ctl));
  ctl->flags = flags;
  ctl->deq_time = deq_time;
  ctl->priority = priority;
  if (corrid) strncpy(ctl->corrid, corrid, sizeof(ctl->corrid) - 1);
  if (replyq) strncpy(ctl->replyqueue, replyq, sizeof(ctl->replyqueue) - 1);
  if (failureq) strncpy(ctl->failurequeue, failureq, sizeof(ctl->failurequeue) - 1);
  ctl->urcode = urcode;
  ctl->delivery_qos = delivery_qos;
  ctl->reply_qos = reply_qos;
  ctl->exp_time = exp_time;
}
*/
import "C"

// Qctl mirrors the TPQCTL fields commonly used by applications.
type Qctl struct {
	Flags        int64
	DeqTime      int64
	Priority     int64
	Corrid       string
	ReplyQueue   string
	FailureQueue string
	UrCode       int64
	DeliveryQos  int64
	ReplyQos     int64
	ExpTime      int64
}

func (q *Qctl) toC() (*C.TPQCTL, func()) {
	if q == nil {
		return nil, func() {}
	}
	corrid := cStringOrNil(q.Corrid)
	replyq := cStringOrNil(q.ReplyQueue)
	failureq := cStringOrNil(q.FailureQueue)
	cleanup := func() {
		freeC(corrid)
		freeC(replyq)
		freeC(failureq)
	}
	var p C.TPQCTL
	C.tux_qctl_init(&p, C.long(q.Flags), C.long(q.DeqTime), C.long(q.Priority),
		corrid, replyq, failureq, C.long(q.UrCode), C.long(q.DeliveryQos),
		C.long(q.ReplyQos), C.long(q.ExpTime))
	return &p, cleanup
}

func cStringOrNil(s string) *C.char {
	if s == "" {
		return nil
	}
	return C.CString(s)
}

// Tpenqueue appends a message to qspace/qname.
func Tpenqueue(qspace, qname string, ctl *Qctl, data any) error {
	cqs := C.CString(qspace)
	defer freeC(cqs)
	cqn := C.CString(qname)
	defer freeC(cqn)
	cctl, done := ctl.toC()
	defer done()
	inp, inlen, err := Pack(data)
	if err != nil {
		return err
	}
	defer freeBuffer(inp)
	if C.tpenqueue(cqs, cqn, cctl, inp, inlen, 0) == -1 {
		return atmiError()
	}
	return nil
}

// Tpdequeue retrieves the next message from qspace/qname.
func Tpdequeue(qspace, qname string, ctl *Qctl, flags int64, outType ...string) (any, error) {
	cqs := C.CString(qspace)
	defer freeC(cqs)
	cqn := C.CString(qname)
	defer freeC(cqn)
	cctl, done := ctl.toC()
	defer done()
	otype := "FML32"
	if len(outType) > 0 && outType[0] != "" {
		otype = outType[0]
	}
	cotype := C.CString(otype)
	defer freeC(cotype)
	outp := C.tux_tpalloc_type(cotype)
	if outp == nil {
		return nil, atmiError()
	}
	defer freeBuffer(outp)
	outlen := C.long(1024)
	if C.tpdequeue(cqs, cqn, cctl, &outp, &outlen, C.long(flags)) == -1 {
		return nil, atmiError()
	}
	return Unpack(outp, outlen)
}
