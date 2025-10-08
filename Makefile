.PHONY: build build-darwin-amd64 build-darwin-arm64 build-linux-amd64 build-linux-arm64 clean test

build: build-darwin-amd64 build-darwin-arm64 build-linux-amd64 build-linux-arm64

build-darwin-amd64:
	mkdir -p pkg/darwin-amd64
	GOOS=darwin GOARCH=amd64 go build -o pkg/darwin-amd64/testclient ./test-client

build-darwin-arm64:
	mkdir -p pkg/darwin-arm64
	GOOS=darwin GOARCH=arm64 go build -o pkg/darwin-arm64/testclient ./test-client

build-linux-amd64:
	mkdir -p pkg/linux-amd64
	GOOS=linux GOARCH=amd64 go build -o pkg/linux-amd64/testclient ./test-client

build-linux-arm64:
	mkdir -p pkg/linux-arm64
	GOOS=linux GOARCH=arm64 go build -o pkg/linux-arm64/testclient ./test-client

clean:
	rm -rf pkg testclient

test:
	go test -v ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

lint: fmt vet

all: lint build

