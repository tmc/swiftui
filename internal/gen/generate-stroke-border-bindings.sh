#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=8da87a128479b7b17244eeb6ba7e6ad90da9d5d1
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

go mod download github.com/tmc/swiftgo
runtime=$(go list -m -f '{{.Dir}}' github.com/tmc/swiftgo)
temp=$(mktemp -d)
trap 'rm -rf -- "$temp"' EXIT
mkdir "$temp/swiftgen"
git -C "$swiftgen_dir" archive --output="$temp/swiftgen.tar" "$swiftgen_commit"
tar -xf "$temp/swiftgen.tar" -C "$temp/swiftgen"
ln -s "$runtime" "$temp/swiftgo"

go -C "$temp/swiftgen" build -o "$temp/swiftgen-bin" ./cmd/swiftgen
"$temp/swiftgen-bin" gen -manifest "$gen_dir/testdata/swiftui-stroke-border.json" -out-dir "$temp/generated"

source=$temp/generated/bordercompose
dest=$module_dir/internal/bordercompose
test -f "$source/swiftgen.manifest.gen.json"
# This constructor calls the newer SwiftGo Type.StoredFields API.
aggregate=$source/exact_stroke_border.gen.go
grep -Fx '//go:build darwin && arm64' "$aggregate" >/dev/null
sed 's|^//go:build darwin && arm64$|//go:build darwin \&\& arm64 \&\& chartsfullstock|' "$aggregate" > "$temp/exact_stroke_border.gen.go"
mv "$temp/exact_stroke_border.gen.go" "$aggregate"
mkdir -p "$dest"
rm -f "$dest"/*.gen.go "$dest"/*.gen.json
cp "$source/"*.gen.go "$source/"*.gen.json "$dest/"
