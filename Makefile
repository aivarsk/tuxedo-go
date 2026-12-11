ifndef TUXDIR
$(error TUXDIR is not set)
endif

override TUXDIR := $(abspath $(TUXDIR))
override SRCDIR := $(abspath $(CURDIR))

export PATH := $(TUXDIR)/bin:$(PATH)
export LD_LIBRARY_PATH := $(TUXDIR)/lib
export FLDTBLDIR32 := $(SRCDIR)/testdata:$(TUXDIR)/udataobj
export FIELDTBLS32 := fields,Usysfl32
export CGO_CFLAGS := -I$(TUXDIR)/include
export CGO_LDFLAGS := -L$(TUXDIR)/lib -Wl,-rpath,$(TUXDIR)/lib
ifneq ($(wildcard $(TUXDIR)/lib/libtirpc.so),)
export CGO_LDFLAGS := $(CGO_LDFLAGS) -ltirpc
endif

.PHONY: check test demo
check: test
	go test -v ./...

test:
	go test ./...

demo: check
	./demo/run.sh
