#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=c89e1c2bc692ff4ab1239c47965bea6bfb45b916
swiftgo_commit=e6167840485b2411265a3dac13abf507dd80de88
swiftgen=${SWIFTGEN_DIR:?set SWIFTGEN_DIR to the SwiftGen checkout}
swiftgo=${SWIFTGO_DIR:?set SWIFTGO_DIR to the pinned SwiftGo checkout}
export GOWORK=off CGO_ENABLED=0

cd "$(dirname "$0")"
[[ $(git -C "$swiftgo" rev-parse HEAD) == "$swiftgo_commit" ]]
[[ -z $(git -C "$swiftgo" status --porcelain) ]]
[[ $(xcrun --sdk macosx --show-sdk-version) == 26.5 ]]
temp=$(mktemp -d)
trap 'rm -rf -- "$temp"' EXIT
mkdir "$temp/swiftgen"
git -C "$swiftgen" archive --output="$temp/swiftgen.tar" "$swiftgen_commit"
tar -xf "$temp/swiftgen.tar" -C "$temp/swiftgen"
ln -s "$(cd "$swiftgo" && pwd)" "$temp/swiftgo"
go -C "$temp/swiftgen" build -o "$temp/swiftgen-bin" ./cmd/swiftgen

target=x86_64-apple-macos26.0
jq --arg target "$target" '
    .package = "webkitbind" | .target = $target
    | .values |= map(select(.goName != "WebView"))
    | .ops |= map(select(.staticOwner != "WebView"))
' ../../testdata/webpage-webkit.json >"$temp/webkit.json"

cache=${SWIFTGEN_CACHE:-"$temp/cache"}
"$temp/swiftgen-bin" gen -manifest "$temp/webkit.json" \
    -cache "$cache" -out-dir "$temp/generated"
"$temp/swiftgen-bin" gen -framework Foundation -interface ../../testdata/webpage-foundation.swiftinterface \
    -type URL,URLRequest -pkg foundationbind -target "$target" -cache "$cache" -out-dir "$temp/generated"

for package in webkitbind foundationbind; do
    source=$temp/generated/$package
    dest=internal/$package
    test -f "$source/swiftgen.manifest.gen.json"
    mkdir -p "$dest"
    rm -f "$dest"/*.gen.go "$dest"/*.gen.json
    cp "$source/"*.gen.go "$source/"*.gen.json "$dest/"
done
