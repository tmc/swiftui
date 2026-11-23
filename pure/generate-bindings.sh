#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=0943a3af4b89655a7f4edfe62c4d7d7906a5dc2a
swiftgo_version=v0.1.1-0.20261123013851-e8d86b589306
export GOWORK=off CGO_ENABLED=0
cd "$(dirname "$0")"
module_dir=$PWD
swiftgen_dir=${SWIFTGEN_DIR:-../../swiftgen}

actual=$(git -C "$swiftgen_dir" rev-parse HEAD)
if [[ $actual != "$swiftgen_commit" ]]; then
    printf 'SwiftGen HEAD is %s, want %s\n' "$actual" "$swiftgen_commit" >&2
    exit 1
fi
sdk=$(xcrun --sdk macosx --show-sdk-version)
if [[ $sdk != 26.5 ]]; then
    printf 'macOS SDK is %s, want 26.5\n' "$sdk" >&2
    exit 1
fi

go mod download "github.com/tmc/swiftgo@$swiftgo_version"
runtime=$(go list -m -f '{{.Dir}}' "github.com/tmc/swiftgo@$swiftgo_version")
temp=$(mktemp -d "${TMPDIR:-/tmp}/swiftuibind.XXXXXXXX")
trap 'rm -rf -- "$temp"' EXIT
mkdir "$temp/swiftgen"
git -C "$swiftgen_dir" archive --output="$temp/swiftgen.tar" "$swiftgen_commit"
tar -xf "$temp/swiftgen.tar" -C "$temp/swiftgen"
ln -s "$runtime" "$temp/swiftgo"

upstream=examples/frameworks/swiftui
# Extend the pinned example's scope while preserving its name map and compiler flags.
recipe=$temp/swiftgen/$upstream/generate.go
sed '/^\/\/go:generate /s/ -type \([^ ]*\) / -type \1,ImageRenderer /' "$recipe" > "$temp/generate.go"
grep -q ',ImageRenderer ' "$temp/generate.go"
mv "$temp/generate.go" "$recipe"
(
    cd "$temp/swiftgen"
    rm -f "$upstream"/*.gen.go "$upstream"/*.gen.json
    go generate "./$upstream"
)

# Generation completes in scratch before replacing the downstream snapshot.
stage=$temp/swiftgen/$upstream
test -f "$stage/image_renderer.gen.go"
test -f "$stage/swiftgen.manifest.gen.json"

dest=$module_dir/internal/swiftuibind
mkdir -p "$dest"
rm -f "$dest"/*.gen.go "$dest"/*.gen.json
cp "$stage/"*.gen.go "$stage/"*.gen.json "$dest/"
