#!/bin/sh
# Build or run the stock arm64 Charts Showcase.
set -eu
case ${1:-} in
    build|run|release-build) ;;
    *) printf 'usage: %s build|run|release-build [go flags and charts args]\n' "$0" >&2; exit 2 ;;
esac
command=$1
shift
if [ "$command" = release-build ]; then
    for arg in "$@"; do
        case $arg in
            -tags|--tags|-tags=*|--tags=*)
                printf '%s\n' 'release-build selects its own build tags' >&2
                exit 2
                ;;
        esac
    done
    command=build
fi
cd "$(dirname "$0")"
export GOWORK=off CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 GOTOOLCHAIN=go1.27.0
if [ "$command" = run ]; then
    exec go run . "$@"
fi
exec go build "$@" .
