#!/usr/bin/env bash
set -euo pipefail

swiftgen_commit=354398cf6e04538fcfa8e67dbfa0646d10f2bd16
charts_swiftgen_commit=9ac191f0afe1257c0a84afd0cd302bf66c49f77d
swiftgo_version=v0.1.1-0.20261123013851-e8d86b589306
export GOWORK=off CGO_ENABLED=0
gen_dir=$(cd -- "$(dirname -- "$0")" && pwd)
module_dir=$(cd -- "$gen_dir/../.." && pwd)
cd "$module_dir"
swiftgen_dir=${SWIFTGEN_DIR:-"$module_dir/../swiftgen"}

actual=$(git -C "$swiftgen_dir" rev-parse HEAD)
if [[ $actual != "$swiftgen_commit" && $actual != "$charts_swiftgen_commit" ]]; then
    printf 'SwiftGen HEAD is %s, want %s or %s\n' "$actual" "$swiftgen_commit" "$charts_swiftgen_commit" >&2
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
mkdir "$temp/swiftgen" "$temp/charts-swiftgen"
git -C "$swiftgen_dir" archive --output="$temp/swiftgen.tar" "$swiftgen_commit"
tar -xf "$temp/swiftgen.tar" -C "$temp/swiftgen"
# Charts needs generic extension carriers and packed optionals. Keep the
# other frameworks on their existing verified generator revision.
git -C "$swiftgen_dir" archive --output="$temp/charts-swiftgen.tar" "$charts_swiftgen_commit"
tar -xf "$temp/charts-swiftgen.tar" -C "$temp/charts-swiftgen"
ln -s "$runtime" "$temp/swiftgo"

upstream=examples/frameworks/swiftui
recipe=$(sed -n 's|^//go:generate go run ../../../cmd/swiftgen gen ||p' "$temp/swiftgen/$upstream/generate.go")
test -n "$recipe"
read -r -a swiftui_args <<< "$recipe"

# Combine the pinned example names with reservations for its new overloads.
sed '$d' "$temp/swiftgen/$upstream/names.json" > "$temp/names.json"
printf ',\n' >> "$temp/names.json"
sed '1d' "$gen_dir/swiftui-name-reservations.json" >> "$temp/names.json"

extra_types=ImageRenderer,Glass,GlassEffectTransition,DefaultGlassEffectShape,GlassEffectContainer,GlassButtonStyle,GlassProminentButtonStyle
extra_types+=,Canvas,GraphicsContext,GraphicsContext.Shading,GraphicsContext.ClipOptions,ColorRenderingMode,FillStyle
extra_types+=,RoundedCornerStyle,Namespace,Namespace.ID
extra_types+=,Form,TextEditor,ColorPicker,NavigationStack,NavigationPath,NavigationLink,DisclosureGroup,GroupBox
extra_types+=,LazyVStack,LazyHStack,PinnedScrollableViews,TabView,DatePicker,Stepper
extra_types+=,Swift.ClosedRange,Swift.PartialRangeFrom,Swift.PartialRangeThrough
sdk_path=$(xcrun --sdk macosx --show-sdk-path)
avkit_interface=$sdk_path/System/Library/Frameworks/_AVKit_SwiftUI.framework/Modules/_AVKit_SwiftUI.swiftmodule/arm64e-apple-macos.swiftinterface
spritekit_interface=$sdk_path/System/Library/Frameworks/_SpriteKit_SwiftUI.framework/Modules/_SpriteKit_SwiftUI.swiftmodule/arm64e-apple-macos.swiftinterface
stage=$temp/bindings

(
    cd "$temp/swiftgen"
    go build -o "$temp/swiftgen-bin" ./cmd/swiftgen
    "$temp/swiftgen-bin" gen "${swiftui_args[@]}" -type "$extra_types" \
        -preserve-imported-c-wrappers=false -protocol SwiftUI.PrimitiveButtonStyle -name-map "$temp/names.json" -out-dir "$stage"
    "$temp/swiftgen-bin" gen -framework AVKit -interface "$avkit_interface" \
        -import SwiftUI -import AVFoundation -type VideoPlayer -macos 26.0 -pkg avkit -out-dir "$stage"
    "$temp/swiftgen-bin" gen -framework Foundation -type Date -macos 26.0 -pkg foundation -out-dir "$stage"
    "$temp/swiftgen-bin" gen -framework SpriteKit -interface "$spritekit_interface" \
        -import SwiftUI -type SpriteView -macos 26.0 -pkg spritekitbind -out-dir "$stage"
)

(
    cd "$temp/charts-swiftgen"
    go build -o "$temp/charts-swiftgen-bin" ./cmd/swiftgen
    "$temp/charts-swiftgen-bin" gen -framework Charts -import CoreFoundation -import SwiftUI -protocol Charts.ChartContent \
        -type Chart,PointMark,LineMark,AnyChartContent,PlottableValue,Chart3D,SurfacePlot,BarMark,MarkDimension,MarkStackingMethod,RuleMark,RectangleMark \
        -pkg chartsbind -name-map "$module_dir/charts-name-reservations.json" -out-dir "$stage"
    # Scope the View protocol extensions to the supported scales. Loading all
    # Charts View extensions would widen the independent Charts catalogue.
    "$temp/charts-swiftgen-bin" gen -framework Charts -interface "$gen_dir/testdata/charts-domain.swiftinterface" \
        -image /System/Library/Frameworks/Charts.framework/Charts -import SwiftUI \
        -type ScaleType,SwiftUICore.AnyView,AnyChartSymbolShape,BasicChartSymbolShape \
        -protocol SwiftUICore.View -protocol Charts.ChartSymbolShape -pkg chartsdomain -out-dir "$stage"
    "$temp/charts-swiftgen-bin" gen -framework Charts -interface "$gen_dir/testdata/charts-annotation.swiftinterface" \
        -image /System/Library/Frameworks/Charts.framework/Charts -import SwiftUI -import CoreFoundation \
        -type AnnotationPosition,AnnotationContext,AnnotationOverflowResolution,AnnotationOverflowResolution.Strategy,AnnotationOverflowResolution.Boundary,SwiftUICore.Alignment,SwiftUICore.AnyView \
        -protocol Charts.ChartContent -pkg chartsannotation -out-dir "$stage"
)

# Replace the checked-in files only after all packages generate.
test -f "$stage/swiftui/image_renderer.gen.go"
test -f "$stage/avkit/video_player.gen.go"
test -f "$stage/chartsbind/chart.gen.go"
test -f "$stage/foundation/date.gen.go"
test -f "$stage/spritekitbind/sprite_view.gen.go"
for package in swiftui avkit chartsbind chartsdomain chartsannotation foundation spritekitbind; do
    test -f "$stage/$package/swiftgen.manifest.gen.json"
done

install_bindings() {
    local source=$stage/$1 dest=$module_dir/internal/$2
    mkdir -p "$dest"
    rm -f "$dest"/*.gen.go "$dest"/*.gen.json
    cp "$source/"*.gen.go "$source/"*.gen.json "$dest/"
}

install_bindings swiftui swiftuibind
install_bindings avkit avkitbind
install_bindings chartsbind chartsbind
install_bindings chartsdomain chartsdomain
install_bindings chartsannotation chartsannotation
install_bindings spritekitbind spritekitbind
install_bindings foundation foundationdatebind
