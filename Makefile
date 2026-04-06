BIN := bin/pilot
VERSION ?= dev
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS := -X github.com/zhanggavin/pilot/internal/meta.Version=$(VERSION) -X github.com/zhanggavin/pilot/internal/meta.Commit=$(COMMIT) -X github.com/zhanggavin/pilot/internal/meta.Date=$(DATE)
LOCAL_BIN ?= $(HOME)/.local/bin

.PHONY: build build-dev test run clean install uninstall version

build:
	go build -ldflags '$(LDFLAGS)' -o $(BIN) ./cmd/pilot

build-dev:
	go build -o $(BIN) ./cmd/pilot

test:
	go test ./...

run:
	go run ./cmd/pilot

version:
	$(BIN) version

clean:
	rm -rf bin

install: build
	mkdir -p $(LOCAL_BIN)
	cp $(BIN) $(LOCAL_BIN)/pilot
	@echo "installed to $(LOCAL_BIN)/pilot"

uninstall:
	rm -f $(LOCAL_BIN)/pilot
