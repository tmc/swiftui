//go:build darwin && arm64

package swiftui_test

import (
	"testing"

	pure "github.com/tmc/swiftui"
)

func TestNativeTableController(t *testing.T) {
	runOnMain(t, pure.ExerciseNativeTable)
}

func TestNativeTableControllerLifetime(t *testing.T) {
	runOnMain(t, pure.ExerciseNativeTableLifetime)
}
