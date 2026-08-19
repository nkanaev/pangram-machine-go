GOEXPERIMENT=simd
BINARY=pangram

build:
	GOEXPERIMENT=$(GOEXPERIMENT) go build -o $(BINARY) .

test:
	GOEXPERIMENT=$(GOEXPERIMENT) go test .

.PHONY: build test
