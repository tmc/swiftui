#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=2b7e92f8c63ffdfe496aa8e5d2b21ea8ae6743a0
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
        -interface "$gen_dir/testdata/charts-axis.swiftinterface" \
        -image /System/Library/Frameworks/Charts.framework/Charts \
        -import SwiftUI \
        -type AxisMarks,AxisGridLine,AxisValue,AxisValueLabel,AxisMarkPreset,AxisMarkPosition,AxisMarkValues,AxisValueLabelOrientation,AxisValueLabelCollisionResolution,AnnotationPosition,SwiftUICore.AnyView,SwiftUICore.Text,SwiftUICore.Alignment,SwiftUICore.UnitPoint,SwiftUICore.StrokeStyle \
        -protocol SwiftUICore.View -protocol Charts.AxisContent -protocol Charts.AxisMark -protocol Charts.Plottable \
        -pack-pair "$gen_dir/testdata/charts-axis-pack-pair.json" \
        -pkg chartsaxis -out-dir "$temp/bindings"
)

source=$temp/bindings/chartsaxis
dest=$module_dir/internal/chartsaxis
test -f "$source/swiftgen.manifest.gen.json"
mkdir -p "$dest"
rm -f "$dest"/*.gen.go "$dest"/*.gen.json
cp "$source/"*.gen.go "$source/"*.gen.json "$dest/"
