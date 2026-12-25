BINARY := bin/ascii
GO_FILES := $(shell find cmd internal -name '*.go' -not -name '*_test.go')
VERSION ?= 0.1.0
DIST := dist
TAG := v$(VERSION)

.PHONY: all run build test integTest release publish dist install fmt vet validate site site-build site-serve clean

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

publish: test vet
	@set -eu; \
	[ -z "$$(git status --porcelain)" ] || { echo "working tree must be clean" >&2; exit 1; }; \
	latest=$$(git tag --list 'v[0-9]*' --sort=-version:refname | head -n 1); \
	[ -n "$$latest" ] || { echo "no existing version tag found" >&2; exit 1; }; \
	version=$${latest#v}; \
	major=$${version%%.*}; rest=$${version#*.}; minor=$${rest%%.*}; patch=$${rest#*.}; \
	case "$$major.$$minor.$$patch" in *[!0-9.]*) echo "latest tag is not semantic versioning: $$latest" >&2; exit 1 ;; esac; \
	tag="v$$major.$$((minor + 1)).0"; \
	git tag "$$tag"; \
	git push origin "$$tag"; \
	echo "Published tag $$tag"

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

site-build:
	rm -rf _site
	mkdir -p _site
	cp -R site/. _site/
	rm -f _site/site_test.go

site: site-build
	python3 -m http.server 8080 --directory _site

clean:
	rm -rf bin $(DIST) _site
