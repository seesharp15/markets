SHELL := /bin/bash
GOFILES := $(shell find . -name '*.go' -not -path './web/*')

.PHONY: all tidy build test proto run-runtime run-ingest run-api

all: build

build: 
	GO111MODULE=on go build ./...

test:
	GO111MODULE=on go test ./...

tidy:
	GO111MODULE=on go mod tidy

proto:
	protoc -I proto --go_out=./gen/go --go_opt=paths=source_relative proto/canonical.proto

run-ingest:
	go run ./cmd/ingest

run-runtime:
	go run ./cmd/runtime

run-api:
	go run ./cmd/api

