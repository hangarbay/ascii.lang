BINARY := bin/ascii
GO_FILES := $(shell find cmd internal -name '*.go' -not -name '*_test.go')
VERSION ?= 0.1.0

.PHONY: all run build test integTest release fmt vet validate clean

all: build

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

release: test
	go build -trimpath -o $(BINARY) -ldflags "-X github.com/hangarbay/ascii.lang/internal/version.Version=$(VERSION)" ./cmd/ascii

fmt:
	gofmt -l cmd internal docs 2>/dev/null; exit 0

vet:
	go vet ./...

validate: build
	./$(BINARY) validate ascii
	./$(BINARY) validate docs/examples --strict

clean:
	rm -rf bin
