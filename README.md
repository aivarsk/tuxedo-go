# Tuxedo-Go

[![CI](https://github.com/aivarsk/tuxedo-go/workflows/CI/badge.svg)](https://github.com/aivarsk/tuxedo-go)

Go bindings for writing Oracle Tuxedo clients and servers, in the same
spirit as [tuxedo-python](https://github.com/aivarsk/tuxedo-python):
the XATMI "good parts" as native Go values, without writing C.

- Synchronous and asynchronous calls: `Tpcall`, `Tpacall`, `Tpgetrply`, `Tpcancel`
- Transactions: `Tpbegin`, `Tpcommit`, `Tpabort`, `Tpgetlev`
- Servers: `Run` with `Tpsvrinit`/`Tpsvrdone` hooks, `Tpadvertise`, `Tpadvertisex`
- FML32 buffers as maps, with nested buffers and multiple occurrences
- `/Q` queues: `Tpenqueue`, `Tpdequeue` with `Qctl`
- Administration: `Tpadmcall` and `.TMIB`
- Return tuple: `Tpcall` and `Tpgetrply` return `(rval, rcode, data, err)`;
  `Tpacall` returns `(cd, err)`
- Resource manager: `Tpopen`, `Tpclose`

## Supported platforms

Builds against Oracle Tuxedo 12.2.x and 22.1, and against
[Fuxedo](https://fuxedo.io). Unit tests and the end-to-end demo
(STRING and FML32 calls, transactions, async calls, /Q queues, and
.TMIB) pass on Oracle Tuxedo 12.2.2, Oracle Tuxedo 22.1, and Fuxedo.
Verified on Linux with Go 1.22+ and GCC via cgo.

## FML32 mapping

Two shapes are supported, matching the Python dict convention:

- Uniform form: `tuxedo.Fml32` is `map[string][]any`. Every field name
  maps to a slice of occurrences.
- Flat form: `map[string]any` is accepted anywhere an FML32 input is
  expected. A single value becomes one occurrence; a `[]any` value
  becomes multiple occurrences. `tuxedo.Normalize` converts a flat map
  to `Fml32` explicitly.

Type mapping:

| FML32 | Go value in |
|-------|-------------|
| `FLD_SHORT` | `int16` |
| `FLD_LONG` | `int` or `int64` (always `int64` on output) |
| `FLD_CHAR` | `byte` |
| `FLD_FLOAT` | `float32` |
| `FLD_DOUBLE` | `float64` |
| `FLD_STRING` | `string` |
| `FLD_CARRAY` | `[]byte` |
| `FLD_FML32` | `Fml32` or `map[string]any` (always `Fml32` on output) |

Other buffers: `string` maps to/from `STRING`, `[]byte` maps to/from
`CARRAY` and `X_OCTET`. Typed buffers from `Tpalloc` are released with
`Buffer.Close()`.

## Building and testing

```sh
export TUXDIR=/path/to/tuxedo
make check     # unit tests
make demo      # end-to-end domain: tmboot, calls, tx, queues, tmshutdown
```

Outside the Makefile, set the cgo flags explicitly:

```sh
CGO_CFLAGS="-I$TUXDIR/include" \
CGO_LDFLAGS="-L$TUXDIR/lib -Wl,-rpath,$TUXDIR/lib" \
  go build ./...
```

On Oracle Tuxedo 22.1, add `-ltirpc` to `CGO_LDFLAGS` (`libtux.so`
there depends on it; the Makefile adds it automatically when
`$TUXDIR/lib/libtirpc.so` exists).

## Client example

```go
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

	rval, rcode, out, err := tuxedo.Tpcall("TOUPPER", "Hello, world!")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(rval, rcode, out.(string))

	// Flat map input is normalized to Fml32 on the reply.
	_, _, reply, err := tuxedo.Tpcall("ECHO_FML", map[string]any{
		"fld_long":   int64(42),
		"fld_string": []any{"first", "second"},
	})
	if err != nil {
		log.Fatal(err)
	}
	f := reply.(tuxedo.Fml32)
	fmt.Println(f["fld_long"], f["fld_string"])
}
```

`Tpcall` and `Tpgetrply` return `(rval, rcode, data, err)`. When a
service returns `TPFAIL`, `rval` is `TPFAIL`, `rcode` and `data` still
carry the service's reply, and `err` is the `TPESVCFAIL` error.
`Tpacall` returns `(cd, err)`; `Tpgetrply` collects the reply.

## Server example

```go
package main

import (
	"log"
	"os"
	"strings"

	"github.com/aivarsk/tuxedo-go"
)

type Server struct{}

func (Server) Tpsvrinit(args []string) int {
	if err := tuxedo.Tpopen(); err != nil {
		return 1
	}
	if err := tuxedo.Tpadvertise("TOUPPER"); err != nil {
		return 1
	}
	return 0
}

func (Server) TOUPPER(info *tuxedo.SvcInfo) {
	tuxedo.Tpreturn(tuxedo.TPSUCCESS, 0, strings.ToUpper(info.Data.(string)))
}

func main() {
	if err := tuxedo.Run(Server{}, os.Args); err != nil {
		log.Fatal(err)
	}
}
```

Service methods are `func(*tuxedo.SvcInfo)` and finish by calling
`tuxedo.Tpreturn(rval, rcode, data)` (safe across dispatch threads).
`Tpsvrinit([]string) int` and `Tpsvrdone()` are optional.

## CI

Push and pull-request builds run the unit tests and the end-to-end
demo against Fuxedo across a Go version matrix, plus Oracle Tuxedo
12.2.2 and 22.1 from prebuilt trees hosted in the private
`aivarsk/tuxedo-installers` repository. Fetching those assets requires
a read-only token secret named `INSTALLERS_TOKEN`.

## License

MIT
