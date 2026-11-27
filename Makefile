BINARY_NAME=changedetectionio_exporter
GOCOVER=go tool cover
GOTESTSUM=go run gotest.tools/gotestsum@latest
GOLANGCILINT=go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0

.DEFAULT_GOAL := all
.PHONY: clean test watch cover run start

all: clean test build

docker:
	docker buildx build --platform linux/amd64,linux/arm64,linux/arm/v7 -t git.sapphic.world/veronoicc/changedetection.io-exporter:latest .

build:
	GOARCH=amd64 GOOS=linux go build -o ./build/${BINARY_NAME} .

run:
	./build/${BINARY_NAME}

start: clean build run

clean:
	go clean
	go clean -testcache
	rm -rf ./build

lint:
	$(GOLANGCILINT) run ./...

test:
	$(GOTESTSUM) -f standard-verbose -- -tags=test -coverprofile=coverage.txt -race -covermode=atomic ./pkg/...

watch:
	$(GOTESTSUM) --watch -f testname -- -tags=test -coverprofile=coverage.txt -race -covermode=atomic ./...

cover:
	$(GOTESTSUM) -f pkgname -- -tags=test -coverprofile=coverage.out -race -covermode=atomic ./pkg/...
	$(GOCOVER) -func=coverage.out
	$(GOCOVER) -html=coverage.out -o coverage.html