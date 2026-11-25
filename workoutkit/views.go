//go:build darwin && arm64

package workoutkit

import "github.com/tmc/swiftui"

// Plan is an owned WorkoutKit plan.
type Plan = swiftui.WorkoutPlan

// DecodePlan decodes a WorkoutKit plan from JSON or binary data.
func DecodePlan(data []byte) (*Plan, error) {
	return swiftui.DecodeWorkoutPlan(data)
}

// Preview creates a SwiftUI workout preview view for plan.
func Preview(plan *Plan) swiftui.View {
	return swiftui.WorkoutPreview(plan)
}
