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
	if err := tuxedo.Tpadvertise("TOUPPER"); err != nil {
		log.Println("advertise:", err)
		return 1
	}
	if err := tuxedo.Tpadvertise("ECHO_FML"); err != nil {
		log.Println("advertise:", err)
		return 1
	}
	return 0
}

func (Server) Tpsvrdone() {
	fmt.Println("server shutdown")
}

func (Server) TOUPPER(info *tuxedo.SvcInfo) tuxedo.Reply {
	return tuxedo.Reply{Data: strings.ToUpper(info.Data.(string)), Rcode: tuxedo.TPSUCCESS}
}

func (Server) ECHO_FML(info *tuxedo.SvcInfo) (any, int32, int) {
	f := info.Data.(tuxedo.Fml32)
	return f, tuxedo.TPSUCCESS, 0
}

func main() {
	if err := tuxedo.Run(Server{}, os.Args); err != nil {
		log.Fatal(err)
	}
}
