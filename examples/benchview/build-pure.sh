#!/bin/sh
# Run a Go command for the generated arm64 Benchview backend.
set -eu
case ${1:-} in
    build|run|test|vet|list|release-build) ;;
    *) printf 'usage: %s build|run|test|vet|list|release-build [go flags and benchview args]\n' "$0" >&2; exit 2 ;;
esac
command=$1
shift
if [ "$command" = release-build ]; then
    command=build
fi
cd "$(dirname "$0")"
export GOWORK=off CGO_ENABLED=0 GOOS=darwin GOARCH=arm64
export GOTOOLCHAIN=go1.27.0
if [ "$command" = run ]; then
    exec go run . "$@"
fi
exec go "$command" "$@" .
