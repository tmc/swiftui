#!/usr/bin/env bash
set -euo pipefail

# Pass swiftgen built from the shared pin with extract -allow-generics.
generator=${1:?usage: bash internal/gen/richcontrols_phase_generate.sh /path/to/swiftgen [output]}
gen_dir=$(cd -- "$(dirname -- "$0")" && pwd)
module_dir=$(cd -- "$gen_dir/../.." && pwd)
output=${2:-$module_dir/internal/gen/richcontrols_phase_plan.gen.json}

init='$s7SwiftUI10AsyncImageV3url5scale11transaction7contentACyxG10Foundation3URLVSg_12CoreGraphics7CGFloatVAA11TransactionVxAA0cD5PhaseOctcfC'
image='$s7SwiftUI15AsyncImagePhaseO5imageAA0D0VSgvg'
error='$s7SwiftUI15AsyncImagePhaseO5errors5Error_pSgvg'
resize='$s7SwiftUI5ImageV9resizable9capInsets12resizingModeAcA04EdgeF0V_AC08ResizingH0OtF'

temp=$(mktemp -d)
trap 'rm -rf -- "$temp"' EXIT
"$generator" extract -allow-generics -target arm64-apple-macos26.0 -file "$gen_dir/richcontrols_phase_probe.swift.txt" -symbol "$init" -symbol "$image" -symbol "$error" -symbol "$resize" > "$temp/records.json"
jq -e --arg init "$init" --arg image "$image" --arg error "$error" --arg resize "$resize" '
    {error:.[$error].Plan, image:.[$image].Plan, init:.[$init].Plan, resize:.[$resize].Plan}
    | select(all(.[]; type == "object"))
    ' "$temp/records.json" > "$temp/plans.json"
mv -- "$temp/plans.json" "$output"
