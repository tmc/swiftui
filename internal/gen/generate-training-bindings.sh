#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=56461cd443a903fc0805c50ecd4ce9cfcc42f3e9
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
)
generator=$temp/swiftgen-bin
charts=/System/Library/Frameworks/Charts.framework/Charts
foundation=/System/Library/Frameworks/Foundation.framework/Foundation
"$generator" gen -framework Charts -interface "$gen_dir/testdata/charts-training.swiftinterface"     -image "$charts" -import SwiftUI -import Foundation -import CoreFoundation     -type AreaMark,PlottableValue,MarkStackingMethod,InterpolationMethod,PlotDimensionScaleRange,ScaleType,SwiftUICore.Axis.Set,SwiftUICore.AnyView,SwiftUICore.Visibility     -protocol SwiftUICore.View -protocol Charts.PositionScaleRange     -pkg chartstraining -out-dir "$temp/generated"
"$generator" gen -framework Charts -interface "$gen_dir/testdata/charts-training-axis.swiftinterface"     -image "$charts" -import SwiftUI -import Foundation -import CoreFoundation     -type AxisTick,AxisTick.Length,AxisValueLabel,AxisValueLabelOrientation,AxisValueLabelCollisionResolution,SwiftUICore.Alignment,SwiftUICore.UnitPoint,SwiftUICore.StrokeStyle,Swift.Never     -protocol Charts.AxisMark -pkg chartstrainingaxis -out-dir "$temp/generated"
"$generator" gen -framework Foundation -interface "$gen_dir/testdata/charts-training-date-format.swiftinterface"     -image "$foundation"     -type Date.FormatStyle,Date.FormatStyle.Symbol.Hour,Date.FormatStyle.Symbol.Hour.AMPMStyle,Date.FormatStyle.Symbol.Minute     -pkg chartstimeformat -out-dir "$temp/generated"

"$generator" gen -framework SwiftUI -interface "$gen_dir/testdata/swiftui-segmented-picker.swiftinterface" \
    -image /System/Library/Frameworks/SwiftUI.framework/SwiftUI -type SegmentedPickerStyle \
    -pkg swiftuisegmented -out-dir "$temp/generated"

for pkg in chartstraining chartstrainingaxis chartstimeformat swiftuisegmented; do
    source=$temp/generated/$pkg
    dest=$module_dir/internal/$pkg
    test -f "$source/swiftgen.manifest.gen.json"
    mkdir -p "$dest"
    rm -f "$dest"/*.gen.go "$dest"/*.gen.json
    cp "$source/"*.gen.go "$source/"*.gen.json "$dest/"
done
