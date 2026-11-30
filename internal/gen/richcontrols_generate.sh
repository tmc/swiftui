#!/usr/bin/env bash
set -euo pipefail

# Pass swiftgen built from the shared pin with extract -allow-generics.
generator=${1:?usage: bash internal/gen/richcontrols_generate.sh /path/to/swiftgen [output]}
gen_dir=$(cd -- "$(dirname -- "$0")" && pwd)
module_dir=$(cd -- "$gen_dir/../.." && pwd)
output=${2:-$module_dir/internal/gen/richcontrols_plans.gen.json}

gauge='$s7SwiftUI5GaugeV5value2in5labelACyxAA9EmptyViewVA2HGqd___SNyqd__GxyXEtcAHRs_AHRs0_AHRs1_SBRd__lufC'
link='$s7SwiftUI4LinkV11destination5labelACyxG10Foundation3URLV_xyXEtcfC'
async_image='$s7SwiftUI10AsyncImageV3url5scaleACyAA0D0VG10Foundation3URLVSg_12CoreGraphics7CGFloatVtcAGRszrlufC'
url='$s10Foundation3URLV6stringACSgSSh_tcfC'

temp=$(mktemp -d)
trap 'rm -rf -- "$temp"' EXIT
"$generator" extract -allow-generics -target arm64-apple-macos26.0 \
    -file "$gen_dir/richcontrols_probe.swift.txt" \
    -symbol "$gauge" -symbol "$link" -symbol "$async_image" -symbol "$url" > "$temp/records.json"
jq -e --arg gauge "$gauge" --arg link "$link" --arg asyncImage "$async_image" --arg url "$url" \
    '{gauge:.[$gauge].Plan, link:.[$link].Plan, asyncImage:.[$asyncImage].Plan, url:.[$url].Plan} | select(all(.[]; type == "object"))' \
    "$temp/records.json" > "$temp/plans.json"
mv -- "$temp/plans.json" "$output"
