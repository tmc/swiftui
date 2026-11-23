#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=8c14509c3bbac59f1209baab0195c8efffabe397
export GOWORK=off CGO_ENABLED=0
cd "$(dirname "$0")"
swiftgen_dir=${SWIFTGEN_DIR:-../../swiftgen}
sdk=$(xcrun --sdk macosx --show-sdk-version)
if [[ $sdk != 26.5 ]]; then
    printf 'macOS SDK is %s, want 26.5\n' "$sdk" >&2
    exit 1
fi

go mod download github.com/tmc/swiftgo
runtime=$(go list -m -f '{{.Dir}}' github.com/tmc/swiftgo)
temp=$(mktemp -d)
trap 'rm -rf -- "$temp"' EXIT
mkdir "$temp/swiftgen"
git -C "$swiftgen_dir" archive --output="$temp/swiftgen.tar" "$swiftgen_commit"
tar -xf "$temp/swiftgen.tar" -C "$temp/swiftgen"
ln -s "$runtime" "$temp/swiftgo"
go -C "$temp/swiftgen" build -o "$temp/swiftgen-bin" ./cmd/swiftgen
cache=${SWIFTGEN_CACHE:-"$temp/cache"}
"$temp/swiftgen-bin" gen -manifest testdata/webpage-webkit.json -cache "$cache" -out-dir "$temp/generated"
"$temp/swiftgen-bin" gen -framework Foundation -interface testdata/webpage-foundation.swiftinterface \
    -type URL,URLRequest -pkg webpagefoundation -target arm64-apple-macos26.0 \
    -cache "$cache" -out-dir "$temp/generated"

for package in webpagebind webpagefoundation; do
    source=$temp/generated/$package
    dest=internal/$package
    test -f "$source/swiftgen.manifest.gen.json"
    mkdir -p "$dest"
    rm -f "$dest"/*.gen.go "$dest"/*.gen.json
    cp "$source/"*.gen.go "$source/"*.gen.json "$dest/"
done
