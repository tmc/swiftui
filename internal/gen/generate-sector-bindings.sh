#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=879e6ed8b35c4d5bd7f12033b3af396df13f8b0a
export GOWORK=off CGO_ENABLED=0
gen_dir=$(cd -- "$(dirname -- "$0")" && pwd)
module_dir=$(cd -- "$gen_dir/../.." && pwd)
cd "$module_dir"
swiftgen_dir=${SWIFTGEN_DIR:-"$module_dir/../swiftgen"}
git -C "$swiftgen_dir" cat-file -e "$swiftgen_commit^{commit}"
test "$(xcrun --sdk macosx --show-sdk-version)" = 26.5
runtime=$(go list -m -f '{{.Dir}}' github.com/tmc/swiftgo)
temp=$(mktemp -d "${TMPDIR:-/tmp}/chartssector.XXXXXXXX")
trap 'find "$temp" -depth -delete' EXIT
mkdir "$temp/swiftgen"
git -C "$swiftgen_dir" archive --output="$temp/swiftgen.tar" "$swiftgen_commit"
tar -xf "$temp/swiftgen.tar" -C "$temp/swiftgen"
ln -s "$runtime" "$temp/swiftgo"
(
    cd "$temp/swiftgen"
    # Give the nested opaque Plottable angle parameter an explicit generic
    # name. Swift resolves the probe to the same stock initializer.
    go run ./cmd/swiftgen gen -framework Charts -interface "$gen_dir/testdata/charts-sector.swiftinterface" \
        -image /System/Library/Frameworks/Charts.framework/Charts -import SwiftUI -import CoreFoundation \
        -type SectorMark,ChartPlotContent,AnnotationPosition,MarkDimension,PlottableValue,SwiftUICore.Alignment,SwiftUICore.AnyView,SwiftUICore.RoundedCornerStyle,SwiftUICore.HierarchicalShapeStyle \
        -protocol SwiftUICore.View -protocol Charts.ChartContent -pkg chartssector -out-dir "$temp/generated"
)
test -f "$temp/generated/chartssector/sector_mark.gen.go"
mkdir -p "$module_dir/internal/chartssector"
cp "$temp/generated/chartssector/"* "$module_dir/internal/chartssector/"
