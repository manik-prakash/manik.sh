.PHONY: dev local fmt vet test lint build

dev:
	go run . -port 2222 -host-key-path .dev/id_ed25519

local:
	go run . -local

fmt:
	gofmt -s -l .

vet:
	go vet ./...

test:
	go test ./...

lint: fmt vet test

build:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/portfolio .
