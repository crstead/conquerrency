.PHONY: build test selftest vet

build:
	go build -o bin/conq ./cmd/conq

test:
	go test -race ./...

vet:
	go vet ./...

selftest: build
	./bin/conq selftest
