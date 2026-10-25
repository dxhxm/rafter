.PHONY: run build test test-race fmt vet tidy smoke docker-build docker-run

# Single source of truth for the Go version: the "go" line in go.mod.
GO_VERSION := $(shell awk '/^go /{print $$2}' go.mod)
IMAGE ?= rafter:local

run:
	go run ./cmd/rafter

build:
	go build -ldflags "-X main.version=dev" -o bin/rafter ./cmd/rafter

test:
	go test ./...

test-race:
	go test -race ./...

fmt:
	gofmt -l -w .

vet:
	go vet ./...

tidy:
	go mod tidy

smoke:
	./scripts/smoke-test.sh

docker-build:
	docker build --build-arg GO_VERSION=$(GO_VERSION) --build-arg VERSION=dev -t $(IMAGE) .

docker-run:
	docker run --rm --name rafter -p 8080:8080 -v rafter-data:/data $(IMAGE)