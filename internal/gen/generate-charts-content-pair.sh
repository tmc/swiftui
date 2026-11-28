#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=dc26f5e1b7eafa5e736c20658ee24714890fee9f
swiftgo_version=v0.1.1-0.20261123013851-e8d86b589306
export GOWORK=off CGO_ENABLED=0
gen_dir=$(cd -- "$(dirname -- "$0")" && pwd)
module_dir=$(cd -- "$gen_dir/../.." && pwd)
cd "$module_dir"
swiftgen_dir=${SWIFTGEN_DIR:-"$module_dir/../swiftgen"}
sdk=$(xcrun --sdk macosx --show-sdk-version)
if [[ $sdk != 26.5 ]]; then
    printf 'macOS SDK is %s, want 26.5\n' "$sdk" >&2
    exit 1
fi

go mod download "github.com/tmc/swiftgo@$swiftgo_version"
runtime=$(go list -m -f '{{.Dir}}' "github.com/tmc/swiftgo@$swiftgo_version")
temp=$(mktemp -d)
trap 'rm -rf -- "$temp"' EXIT
mkdir "$temp/swiftgen"
git -C "$swiftgen_dir" archive --output="$temp/swiftgen.tar" "$swiftgen_commit"
tar -xf "$temp/swiftgen.tar" -C "$temp/swiftgen"
ln -s "$runtime" "$temp/swiftgo"

(
    cd "$temp/swiftgen"
    go build -o "$temp/swiftgen-bin" ./cmd/swiftgen
    "$temp/swiftgen-bin" gen -framework Charts \
        -interface "$gen_dir/testdata/charts-content-pair.swiftinterface" \
        -image /System/Library/Frameworks/Charts.framework/Charts \
        -import SwiftUI \
        -type Chart -protocol Charts.ChartContent \
        -pack-pair "$gen_dir/testdata/charts-content-pack-pair.json" \
        -pkg chartspair -out-dir "$temp/bindings"
)

source=$temp/bindings/chartspair
dest=$module_dir/internal/chartspair
test -f "$source/swiftgen.manifest.gen.json"
mkdir -p "$dest"
rm -f "$dest"/*.gen.go "$dest"/*.gen.json
cp "$source/"*.gen.go "$source/"*.gen.json "$dest/"
