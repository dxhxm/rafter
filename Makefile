.PHONY: run build test test-race fmt vet tidy smoke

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