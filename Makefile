APP := crawlforge
VERSION ?= 1.0.0
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all build test race vet fmt fmt-check cover run-demo docker clean

all: fmt-check vet test build

build:
	@mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(APP) ./cmd/crawlforge

test:
	go test -v ./...

race:
	go test -race -count=1 ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "Unformatted files:" && gofmt -l . && exit 1)

cover:
	go test -coverpkg=./... -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 1

run-demo: build
	./bin/$(APP) demo --format text

docker:
	docker build -t mghdotco/$(APP):$(VERSION) .

clean:
	rm -rf bin dist coverage.out coverage.html crawlforge-data
