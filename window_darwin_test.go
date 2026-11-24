//go:build darwin && arm64

package swiftui_test

import (
	"testing"

	pure "github.com/tmc/swiftui"
)

func TestWindowRenderLifetime(t *testing.T) {
	runOnMain(t, pure.ExerciseWindowLifetime)
}

func TestRunWindowRestartsAfterDispatchClose(t *testing.T) {
	runOnMain(t, pure.ExerciseRunWindowRestart)
}
