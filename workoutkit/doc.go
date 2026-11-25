//go:build darwin && arm64

// Package workoutkit provides pure-Go SwiftUI bindings for Apple's
// WorkoutKit framework on macOS (darwin/arm64, CGO_ENABLED=0).
//
// Decode a serialized [WorkoutPlan] with [DecodeWorkoutPlan] and render it
// with [WorkoutPreview]:
//
//	plan, err := workoutkit.DecodeWorkoutPlan(data)
//	if err != nil {
//		return err
//	}
//	view := workoutkit.WorkoutPreview(plan)
package workoutkit
