//go:build darwin && arm64

package pure_test

import (
	"testing"

	"github.com/tmc/swiftui/pure"
)

func TestNativeTableController(t *testing.T) {
	runOnMain(t, pure.ExerciseNativeTable)
}

func TestNativeTableControllerLifetime(t *testing.T) {
	runOnMain(t, pure.ExerciseNativeTableLifetime)
}
