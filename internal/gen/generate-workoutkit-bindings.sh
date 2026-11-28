#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=ad7042aff30b27a5799c2b8db563e12fcec29131
swiftgo_version=v0.1.1-0.20261123013851-e8d86b589306
export GOWORK=off CGO_ENABLED=0
gen_dir=$(cd -- "$(dirname -- "$0")" && pwd)
module_dir=$(cd -- "$gen_dir/../.." && pwd)
cd "$module_dir"
swiftgen_dir=${SWIFTGEN_DIR:-"$module_dir/../swiftgen"}
if ! git -C "$swiftgen_dir" cat-file -e "$swiftgen_commit^{commit}"; then
    printf 'SwiftGen checkout does not contain %s\n' "$swiftgen_commit" >&2
    exit 1
fi
sdk=$(xcrun --sdk macosx --show-sdk-version)
if [[ $sdk != 26.5 ]]; then
    printf 'macOS SDK is %s, want 26.5\n' "$sdk" >&2
    exit 1
fi

go mod download "github.com/tmc/swiftgo@$swiftgo_version"
runtime=$(go list -m -f '{{.Dir}}' "github.com/tmc/swiftgo@$swiftgo_version")
scratch=$(mktemp -d "${TMPDIR:-/tmp}/workoutkitbind.XXXXXXXX")
trap 'find "$scratch" -depth -delete' EXIT
mkdir "$scratch/swiftgen"
git -C "$swiftgen_dir" archive --output="$scratch/swiftgen.tar" "$swiftgen_commit"
tar -xf "$scratch/swiftgen.tar" -C "$scratch/swiftgen"
ln -s "$runtime" "$scratch/swiftgo"

bindings=$module_dir/internal/workoutkitbind
(
    cd "$scratch/swiftgen"
    go run ./cmd/swiftgen gen -manifest "$bindings/workoutkit.json" -o "$scratch/workoutkit.gen.go"
)
cp "$scratch/workoutkit.gen.go" "$bindings/workoutkit.gen.go"
