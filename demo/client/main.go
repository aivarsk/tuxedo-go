package main

import (
	"fmt"
	"log"

	"github.com/aivarsk/tuxedo-go"
)

func main() {
	if err := tuxedo.Tpinit(nil); err != nil {
		log.Fatal(err)
	}
	defer tuxedo.Tpterm()

	rval, rcode, reply, err := tuxedo.Tpcall("TOUPPER", "Hello, world!")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(rval, rcode, reply.(string))

	_, _, reply, err = tuxedo.Tpcall("ECHO_FML", map[string]any{
		"fld_long":   int64(42),
		"fld_string": []any{"first", "second"},
	})
	if err != nil {
		log.Fatal(err)
	}
	f := reply.(tuxedo.Fml32)
	fmt.Println(f["fld_long"], f["fld_string"])

	if err := tuxedo.Tpbegin(30, 0); err != nil {
		log.Fatal(err)
	}
	if _, _, _, err := tuxedo.Tpcall("TOUPPER", "in transaction"); err != nil {
		log.Fatal(err)
	}
	if err := tuxedo.Tpcommit(0); err != nil {
		log.Fatal(err)
	}
	fmt.Println("transaction committed")

	cd, err := tuxedo.Tpacall("TOUPPER", "async", 0)
	if err != nil {
		log.Fatal(err)
	}
	_, _, reply, err = tuxedo.Tpgetrply(&cd, 0)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(reply.(string))

	rval, rcode, reply, err = tuxedo.Tpcall("FAIL_WITH_REPLY", "ignored")
	if err == nil || rval != tuxedo.TPFAIL || rcode != 42 {
		log.Fatalf("expected TPFAIL rcode=42 with reply, got rval=%d rcode=%d err=%v", rval, rcode, err)
	}
	fmt.Println("application failure:", rval, rcode, reply.(string))

	ctl := &tuxedo.Qctl{Flags: 0x00001, Corrid: "demo-1"}
	if err := tuxedo.Tpenqueue("QSPACE", "QNAME", ctl, map[string]any{"fld_string": "queued"}); err != nil {
		log.Fatal(err)
	}
	qreply, err := tuxedo.Tpdequeue("QSPACE", "QNAME", &tuxedo.Qctl{}, 0)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(qreply.(tuxedo.Fml32)["fld_string"])

	_, _, mib, err := tuxedo.Tpcall(".TMIB", map[string]any{
		"TA_CLASS":     "T_SERVER",
		"TA_OPERATION": "GET",
	})
	if err != nil {
		log.Fatal(err)
	}
	servers := mib.(tuxedo.Fml32)["TA_SRVID"]
	fmt.Println("tmib servers:", len(servers))
}
