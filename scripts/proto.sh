#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
. ./scripts/env.sh
mkdir -p "$GOBIN"
cp scripts/proto.package.json .tools/package.json
cp scripts/proto.package-lock.json .tools/package-lock.json
[ -x "$GOBIN/protoc-gen-go" ] || go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
[ -x "$GOBIN/protoc-gen-go-grpc" ] || go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
[ -x "$GOBIN/protoc-gen-grpc-gateway" ] || go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.19.1
[ -x "$GOBIN/protoc-gen-openapiv2" ] || go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.19.1
[ -x .tools/node_modules/.bin/protoc-gen-ts_proto ] || npm ci --prefix .tools --ignore-scripts --no-audit --no-fund --package-lock-only=false
buf generate --template ./proto/buf.gen.yaml ./proto --exclude-path ./proto/google --output ./proto
