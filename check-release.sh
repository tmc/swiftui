#!/bin/sh
set -eu

module=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
export GOWORK=off CGO_ENABLED=0

if [ "$#" -ne 0 ]; then
	for archive do
		shift
		case "$archive" in
			/*) set -- "$@" "$archive" ;;
			*) set -- "$@" "$PWD/$archive" ;;
		esac
	done
	cd "$module"
	exec go run ./internal/cmd/checkpayload "$@"
fi

cd "$module"
scratch=$(mktemp -d)
trap 'rm -f "$scratch/release.zip"; rmdir "$scratch"' EXIT
git archive --format=zip --output="$scratch/release.zip" HEAD
go run ./internal/cmd/checkpayload "$scratch/release.zip"
