.DEFAULT_GOAL := build
.PHONY: build run proto test lint
build:
	. ./scripts/env.sh; go build -o build/boilerplate ./bin
run:
	. ./scripts/env.sh; go run ./bin serve
proto:
	sh ./scripts/proto.sh
test:
	. ./scripts/env.sh; go test ./...
lint:
	. ./scripts/env.sh; go vet ./...
	@test -z "$$(gofmt -l bin server storage internal)"
