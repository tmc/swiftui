#!/bin/sh
# Run a Go command for the arm64 Benchview backend using a temporary module file.
set -eu
cd "$(dirname "$0")/../.."
root=$(pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
export GOWORK=off CGO_ENABLED=0 GOOS=darwin GOARCH=arm64
export GOTOOLCHAIN=go1.27.0
cp go.mod "$tmp/benchview.mod"
cp go.sum "$tmp/benchview.sum"
go mod edit -modfile="$tmp/benchview.mod" -go=1.27.0 \
	-require=github.com/tmc/swiftui/pure@v0.0.0 \
	-replace="github.com/tmc/swiftui/pure=$root/pure"
command=$1
shift
go "$command" -modfile="$tmp/benchview.mod" -mod=mod -tags=benchviewpure "$@" ./examples/benchview
