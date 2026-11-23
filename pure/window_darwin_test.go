//go:build darwin && arm64

package pure_test

import (
	"testing"

	"github.com/tmc/swiftui/pure"
)

func TestWindowRenderLifetime(t *testing.T) {
	runOnMain(t, pure.ExerciseWindowLifetime)
}

func TestRunWindowRestartsAfterDispatchClose(t *testing.T) {
	runOnMain(t, pure.ExerciseRunWindowRestart)
}
