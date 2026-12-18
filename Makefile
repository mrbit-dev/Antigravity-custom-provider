APP := arg-luna
VERSION ?= 0.1.0
DIST ?= dist
GO ?= go

.PHONY: build test race vet fmt release checksums manifest metadata artifact-verify run

build:
	$(GO) build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X arg-luna/internal/buildinfo.Version=$(VERSION)" -o bin/$(APP) ./cmd/arg-luna

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

release:
	mkdir -p $(DIST)
	GOOS=windows GOARCH=amd64 $(GO) build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X arg-luna/internal/buildinfo.Version=$(VERSION)" -o $(DIST)/$(APP)-windows-amd64.exe ./cmd/arg-luna
	GOOS=windows GOARCH=arm64 $(GO) build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X arg-luna/internal/buildinfo.Version=$(VERSION)" -o $(DIST)/$(APP)-windows-arm64.exe ./cmd/arg-luna
	GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X arg-luna/internal/buildinfo.Version=$(VERSION)" -o $(DIST)/$(APP)-linux-amd64 ./cmd/arg-luna
	GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X arg-luna/internal/buildinfo.Version=$(VERSION)" -o $(DIST)/$(APP)-linux-arm64 ./cmd/arg-luna
	GOOS=darwin GOARCH=amd64 $(GO) build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X arg-luna/internal/buildinfo.Version=$(VERSION)" -o $(DIST)/$(APP)-darwin-amd64 ./cmd/arg-luna
	GOOS=darwin GOARCH=arm64 $(GO) build -trimpath -ldflags "-s -w -X main.version=$(VERSION) -X arg-luna/internal/buildinfo.Version=$(VERSION)" -o $(DIST)/$(APP)-darwin-arm64 ./cmd/arg-luna
	$(MAKE) metadata
	$(MAKE) manifest

metadata:
	$(GO) run ./cmd/arg-luna release-metadata --dir=$(DIST) --version=$(VERSION)

manifest:
	$(GO) run ./cmd/arg-luna release-manifest --dir=$(DIST) --version=$(VERSION)

checksums: manifest

artifact-verify:
	$(GO) run ./cmd/arg-luna release-verify --dir=$(DIST)

run:
	$(GO) run ./cmd/arg-luna serve
