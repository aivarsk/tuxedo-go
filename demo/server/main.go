package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/aivarsk/tuxedo-go"
)

type Server struct{}

func (Server) Tpsvrinit(args []string) int {
	if err := tuxedo.Tpopen(); err != nil {
		log.Println("tpopen:", err)
		return 1
	}
	for _, svc := range []string{"TOUPPER", "ECHO_FML", "FAIL_WITH_REPLY"} {
		if err := tuxedo.Tpadvertise(svc); err != nil {
			log.Println("advertise:", err)
			return 1
		}
	}
	return 0
}

func (Server) Tpsvrdone() {
	fmt.Println("server shutdown")
}

func (Server) TOUPPER(info *tuxedo.SvcInfo) {
	tuxedo.Tpreturn(tuxedo.TPSUCCESS, 0, strings.ToUpper(info.Data.(string)))
}

func (Server) ECHO_FML(info *tuxedo.SvcInfo) {
	tuxedo.Tpreturn(tuxedo.TPSUCCESS, 0, info.Data.(tuxedo.Fml32))
}

func (Server) FAIL_WITH_REPLY(info *tuxedo.SvcInfo) {
	tuxedo.Tpreturn(tuxedo.TPFAIL, 42, "business rejected")
}

func main() {
	if err := tuxedo.Run(Server{}, os.Args); err != nil {
		log.Fatal(err)
	}
}
