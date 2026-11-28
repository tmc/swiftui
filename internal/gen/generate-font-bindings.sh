#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=dc26f5e1b7eafa5e736c20658ee24714890fee9f
swiftgo_version=v0.1.1-0.20261123013851-e8d86b589306
export GOWORK=off CGO_ENABLED=0 GOTOOLCHAIN=go1.27.0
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

compiler=$(xcrun swiftc --version)
if [[ $compiler != *'Apple Swift version 6.3.3 (swiftlang-6.3.3.1.3 clang-2100.1.1.101)'* ]]; then
    printf 'unexpected Swift compiler: %s\n' "$compiler" >&2
    exit 1
fi

go mod download "github.com/tmc/swiftgo@$swiftgo_version"
runtime=$(go list -m -f '{{.Dir}}' "github.com/tmc/swiftgo@$swiftgo_version")
scratch=$(mktemp -d)
trap 'find "$scratch" -depth -delete' EXIT
mkdir "$scratch/swiftgen"
git -C "$swiftgen_dir" archive --output="$scratch/swiftgen.tar" "$swiftgen_commit"
tar -xf "$scratch/swiftgen.tar" -C "$scratch/swiftgen"
ln -s "$runtime" "$scratch/swiftgo"
(
    cd "$scratch/swiftgen"
    go run ./cmd/swiftgen gen -framework SwiftUI -macos 15.0 \
        -type Font,Font.Weight,Font.Design -pkg swiftuifont -out-dir "$scratch/bindings"
)

out=$module_dir/internal/swiftuifont
test -f "$scratch/bindings/swiftuifont/font.gen.go"
test -f "$scratch/bindings/swiftuifont/swiftgen.manifest.gen.json"
mkdir -p "$out"
find "$out" -maxdepth 1 -type f \( -name '*.gen.go' -o -name '*.gen.json' \) -delete
cp "$scratch/bindings/swiftuifont/"*.gen.go "$scratch/bindings/swiftuifont/"*.gen.json "$out/"
