//go:build darwin && arm64

package workoutkit

import "github.com/tmc/swiftui"

// WorkoutPlan is an owned stock WorkoutKit plan.
type WorkoutPlan = swiftui.WorkoutPlan

// DecodeWorkoutPlan decodes a WorkoutKit plan from JSON/binary data.
func DecodeWorkoutPlan(data []byte) (*WorkoutPlan, error) {
	return swiftui.DecodeWorkoutPlan(data)
}

// WorkoutPreview creates a stock SwiftUI workout preview view for plan.
func WorkoutPreview(plan *WorkoutPlan) swiftui.View {
	return swiftui.WorkoutPreview(plan)
}
