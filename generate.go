//go:build darwin && arm64

package swiftui

//go:generate bash internal/gen/generate-bindings.sh
//go:generate bash internal/gen/generate-charts-axis.sh
//go:generate bash internal/gen/generate-charts-content-pair.sh
//go:generate bash internal/gen/generate-font-bindings.sh
//go:generate bash internal/gen/generate-sector-bindings.sh
//go:generate bash internal/gen/generate-stroke-border-bindings.sh
//go:generate bash internal/gen/generate-training-bindings.sh
//go:generate bash internal/gen/generate-webpage-bindings.sh
//go:generate bash internal/gen/generate-workoutkit-bindings.sh
//go:generate bash internal/gen/generate-wave-d.sh
//go:generate bash internal/gen/generate-wave-d-tier2.sh
//go:generate go run ./internal/cmd/genstubs
