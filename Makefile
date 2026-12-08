BINARY := bin/ascii
GO_FILES := $(shell find cmd internal -name '*.go' -not -name '*_test.go')
VERSION ?= 0.1.0
DIST := dist
TAG := v$(VERSION)

.PHONY: all run build test integTest release dist install fmt vet validate clean

all: build

BINDIR_DIR ?= /usr/local/bin

run: build
	./$(BINARY) help

$(BINARY): $(GO_FILES) | bin
	go build -o $(BINARY) ./cmd/ascii

bin:
	mkdir -p bin

build: $(BINARY)

test:
	go test ./...

integTest:
	go test -tags=integration ./...

release: test dist

dist:
	rm -rf $(DIST)
	mkdir -p $(DIST)/stage
	for os in darwin linux; do \
	  for arch in amd64 arm64; do \
	    GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -trimpath \
	      -o $(DIST)/stage/ascii \
	      -ldflags "-X github.com/hangarbay/ascii.lang/internal/version.Version=$(VERSION)" \
	      ./cmd/ascii || exit 1; \
	    tar -C $(DIST)/stage -czf $(DIST)/ascii-$(TAG)-$$os-$$arch.tar.gz ascii || exit 1; \
	  done; \
	done
	cd $(DIST) && rm -rf stage
	cd $(DIST) && if command -v sha256sum >/dev/null 2>&1; then sha256sum *.tar.gz > checksums.txt; else shasum -a 256 *.tar.gz > checksums.txt; fi

install:
	mkdir -p $(BINDIR_DIR)
	install -m 0755 $(BINARY) $(BINDIR_DIR)/ascii

fmt:
	gofmt -l cmd internal docs 2>/dev/null; exit 0

vet:
	go vet ./...

validate: build
	./$(BINARY) validate ascii
	./$(BINARY) validate docs/examples --strict

clean:
	rm -rf bin $(DIST)
