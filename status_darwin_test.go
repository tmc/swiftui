//go:build darwin && arm64

package swiftui_test

import (
	"math"
	"testing"

	"github.com/tmc/swiftgo/swiftcall"
	pure "github.com/tmc/swiftui"
)

func TestMenuBarValidationAndSound(t *testing.T) {
	opens := swiftcall.OpenCount()
	for _, c := range []pure.MenuBarConfig{
		{Width: -1}, {Width: math.Inf(1)}, {Height: math.NaN()}, {SystemImage: "bad\x00symbol"},
	} {
		if err := pure.RunMenuBar(c, nil); err == nil {
			t.Fatalf("RunMenuBar accepted invalid config %+v", c)
		}
	}
	if got := swiftcall.OpenCount(); got != opens {
		t.Fatalf("invalid menu bar config opened %d Swift images", got-opens)
	}
	pure.UpdateMenuBarStatus("inactive", "", pure.MenuBarLabelStyle{})
	runOnMain(t, pure.CheckSystemSoundLookup)
}

func TestMenuBarPopoverLifecycle(t *testing.T) {
	runOnMain(t, pure.ExerciseMenuBarPopover)
}

func TestCombinedMenuBarKeepsRunning(t *testing.T) {
	runOnMain(t, pure.ExerciseCombinedMenuBar)
}

func TestBareStatusItem(t *testing.T) {
	runOnMain(t, pure.ExerciseBareStatusItem)
}

func TestMenuBarIntrinsicSizing(t *testing.T) {
	runOnMain(t, pure.ProbeIntrinsicStatusSize)
}

func TestMenuBarQueueTeardown(t *testing.T) {
	runOnMain(t, pure.ProbeStatusQueueTeardown)
}

func TestMenuBarActivationPolicyRestoration(t *testing.T) {
	runOnMain(t, pure.ExerciseMenuBarPolicyRestoration)
}

func TestMenuBarLaunchWaitsForVisibleAnchor(t *testing.T) {
	runOnMain(t, pure.ExerciseMenuBarDelayedAnchor)
}

func TestMenuBarDoubleClose(t *testing.T) {
	runOnMain(t, pure.ProbeStatusDoubleClose)
}
