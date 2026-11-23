#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=c124ca88f61fbc432c0e318be9a430f2bf134e04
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
(
    cd "$temp/swiftgen"
    rm -f "$upstream"/*.gen.go "$upstream"/*.gen.json
    go generate "./$upstream"
)

# Check the complete file set and bytes against the pinned generated output.
stage=$temp/bindings
mkdir "$stage"
cp "$temp/swiftgen/$upstream/"*.gen.go "$temp/swiftgen/$upstream/"*.gen.json "$stage/"
git -C "$swiftgen_dir" ls-tree --name-only "$swiftgen_commit:$upstream" |
    grep -E '\.gen\.(go|json)$' > "$temp/pinned"
(cd "$stage" && printf '%s\n' *.gen.go *.gen.json | LC_ALL=C sort) > "$temp/generated"
diff -u "$temp/pinned" "$temp/generated"
while IFS= read -r file; do
    git -C "$swiftgen_dir" show "$swiftgen_commit:$upstream/$file" | cmp - "$stage/$file"
done < "$temp/pinned"

dest=$module_dir/internal/swiftuibind
mkdir -p "$dest"
rm -f "$dest"/*.gen.go "$dest"/*.gen.json
cp "$stage/"* "$dest/"
