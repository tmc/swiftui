#!/bin/sh
# Run the comparison backend from the example's Go 1.27 module.
set -eu
case ${1:-} in
    run|build|test) command=$1 ;;
    *) printf 'usage: %s build|run|test [go flags and hello-world args]\n' "$0" >&2; exit 2 ;;
esac
shift
cd "$(dirname "$0")"
export GOWORK=off CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 GOTOOLCHAIN=go1.27.0
case $command in
    build) go build -mod=readonly -tags=hellopure "$@" . ;;
    run) go run -mod=readonly -tags=hellopure . "$@" ;;
    test) go test -mod=readonly -tags=hellopure . "$@" ;;
esac
