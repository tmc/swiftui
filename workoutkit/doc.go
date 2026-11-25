//go:build darwin && arm64

// Package workoutkit provides pure-Go SwiftUI bindings for Apple's
// WorkoutKit framework on macOS (darwin/arm64, CGO_ENABLED=0).
//
// Decode a serialized [Plan] with [DecodePlan] and render it with [Preview]:
//
//	plan, err := workoutkit.DecodePlan(data)
//	if err != nil {
//		return err
//	}
//	view := workoutkit.Preview(plan)
package workoutkit
