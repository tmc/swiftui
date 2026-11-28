#!/usr/bin/env bash
set -euo pipefail

export GOWORK=off CGO_ENABLED=0
swiftgen_commit=ab845a2b69096aca06a2ccbd4b90112cb1b61dfd
module_dir=$(cd -- "$(dirname -- "$0")/../.." && pwd)
swiftgen_dir=${SWIFTGEN_DIR:-"$module_dir/../swiftgen"}
cd "$module_dir"
sdk=$(xcrun --sdk macosx --show-sdk-version)
if [[ $sdk != 26.5 ]]; then
    printf 'macOS SDK is %s, want 26.5\n' "$sdk" >&2
    exit 1
fi
temp=$(mktemp -d)
trap 'rm -rf -- "$temp"' EXIT
mkdir "$temp/source"
git -C "$swiftgen_dir" archive "$swiftgen_commit" | tar -x -C "$temp/source"
go -C "$temp/source" build -o "$temp/swiftgen" ./cmd/swiftgen

extract_declarations() {
    local source=$1
    shift
    local name
    for name; do
        awk -v name="$name" '
          $0 ~ "^(func (\\(l \\*Library\\) )?|type )" name "(\\(|\\[| interface)" {
            found = 1
            printing = 1
          }
          printing { print }
          printing && /^}/ { print ""; exit }
          END { if (!found) exit 1 }
        ' "$source"
    done
}

types=NavigationSplitView,NavigationSplitViewVisibility,NavigationSplitViewColumn
types+=,BalancedNavigationSplitViewStyle,ProminentDetailNavigationSplitViewStyle,AutomaticNavigationSplitViewStyle
types+=,Binding,EmptyView
"$temp/swiftgen" gen -framework SwiftUI -macos 26.0 -type "$types" -pkg swiftuibind -out-dir "$temp/navigation"
source=$temp/navigation/swiftuibind
cp "$source/"*navigation_split*.gen.go internal/swiftuibind/
{
    sed '/^func readDirectArg/,$d; /"runtime"/d; /"github.com\/tmc\/swiftgo\/swiftclosure"/d' "$source/helpers.gen.go"
    extract_declarations "$source/helpers.gen.go" \
        readDirectArg checkAdopt valArgPtr valArgDirect valClone validSwiftType witnessTable typeAndWitness
} > internal/swiftuibind/wave_d_abi.gen.go
"$(go env GOROOT)/bin/gofmt" -w internal/swiftuibind/wave_d_abi.gen.go

types=LinearGradient,RadialGradient,Gradient,UnitPoint,Color,GeometryReader,GeometryProxy,CoordinateSpace
"$temp/swiftgen" gen -framework SwiftUI -macos 26.0 -type "$types" -pkg swiftuibind -out-dir "$temp/geometry"
source=$temp/geometry/swiftuibind
for file in linear_gradient radial_gradient geometry_reader; do
    cp "$source/$file.gen.go" internal/swiftuibind/
done
# Reuse the existing generated CoordinateSpace2 carrier. The unsuffixed
# name is already used by the View.coordinateSpace extension.
sed 's/\*CoordinateSpace)/\*CoordinateSpace2)/' "$source/geometry_proxy.gen.go" > internal/swiftuibind/geometry_proxy.gen.go
{
    sed '/^func readDirectArg/,$d; /"runtime"/d; /"github.com\/tmc\/swiftgo"/d; /"github.com\/tmc\/swiftgo\/swiftcall"/d' "$source/helpers.gen.go"
    sed -n '/^\/\/ BorrowedValueBuilder /,/^type builderFallback/{ /^type builderFallback/d; p; }' "$source/helpers.gen.go"
} > internal/swiftuibind/geometry_builder.gen.go
"$(go env GOROOT)/bin/gofmt" -w internal/swiftuibind/geometry_builder.gen.go

"$temp/swiftgen" gen -framework _WebKit_SwiftUI -macos 26.0 -all-types \
    -protocol SwiftUICore.View -pkg webpagebind -out-dir "$temp/webkit"
source=$temp/webkit/webpagebind
# Keep the existing recipe for the WebPage and URLRequest owners. The overlay
# generator supplies the extensions and their argument types.
for file in visibility web_view_back_forward_navigation_gestures_behavior \
    web_view_element_fullscreen_behavior web_view_link_preview_behavior web_view_magnification_gestures_behavior; do
    cp "$source/$file.gen.go" internal/webpagebind/
done
cp "$source/functions.gen.go" internal/webpagebind/modifiers.gen.go
{
    sed '/^func readDirectArg/,$d; /"runtime"/d; /"github.com\/tmc\/swiftgo\/swiftclosure"/d; /"github.com\/tmc\/swiftgo\/swiftstring"/d' "$source/helpers.gen.go"
    extract_declarations "$source/protocols.gen.go" SwiftValue View TextSelectability
    extract_declarations "$source/helpers.gen.go" checkAdopt validSwiftType witnessTable typeAndWitness callBoundIndirectSelf
} > internal/webpagebind/modifier_abi.gen.go
"$(go env GOROOT)/bin/gofmt" -w internal/webpagebind/modifier_abi.gen.go
