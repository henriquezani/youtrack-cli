BINARY := bin/youtrack

.PHONY: build test race fmt vet lint clean

build:
	go build -o $(BINARY) ./cmd/youtrack

test:
	go test ./...

race:
	go test ./... -race

fmt:
	gofmt -w .

vet:
	go vet ./...

lint: vet
	@test -z "$$(gofmt -l .)" || (echo "arquivos fora do gofmt:"; gofmt -l .; exit 1)

clean:
	rm -rf bin dist
