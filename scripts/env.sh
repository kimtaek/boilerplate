#!/bin/sh
# Source from the repository root to keep all tool writes inside this project.
export GOCACHE="$PWD/.cache/go-build"
export GOPATH="$PWD/.cache/go"
export GOMODCACHE="$GOPATH/pkg/mod"
export GOBIN="$PWD/.tools/bin"
export XDG_CACHE_HOME="$PWD/.cache"
export npm_config_cache="$PWD/.cache/npm"
export PATH="$GOBIN:$PWD/.tools/node_modules/.bin:$PATH"
export TMPDIR="$PWD/.cache/tmp"
export GOTMPDIR="$TMPDIR"
mkdir -p "$TMPDIR"
