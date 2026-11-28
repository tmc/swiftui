//go:build darwin && arm64

// Package workoutkitbind binds the stock WorkoutKit SwiftUI preview and its
// inputs. The declarations in workoutkit.json are compiler-verified probes.
package workoutkitbind

//go:generate bash ../gen/generate-workoutkit-bindings.sh
