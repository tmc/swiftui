//go:build darwin && arm64

package swiftui_test

import (
	"fmt"
	"math"
	"testing"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func TestAnimationTiming(t *testing.T) {
	runOnMain(t, func() error {
		lib, err := swiftuibind.Open()
		if err != nil {
			return err
		}
		defer lib.Close()
		current, err := currentAnimation(lib.SwiftLibrary())
		if err != nil {
			return err
		}
		state := ui.NewState(0)
		host, err := ui.NewHostWithLib(lib, func() ui.Viewable {
			return ui.Textf("%d", state.Get()).MonospacedDigit()
		})
		if err != nil {
			return err
		}
		defer host.Close()

		for _, tc := range []struct {
			name      string
			animation ui.Animation
			wantAnim  bool
		}{
			{"interactive-spring-preset", ui.AnimationInteractiveSpring, true},
			{"interactive-spring-ctor", ui.InteractiveSpringAnimation(0.15, 0.86, 0.25), true},
			{"delay", ui.AnimationEaseInOut.Delay(0.1), true},
			{"speed", ui.AnimationEaseIn.Speed(2.0), true},
			{"repeat-count", ui.LinearAnimation(0.2).RepeatCount(3, true), true},
			{"repeat-count-no-autoreverse", ui.EaseOutAnimation(0.2).RepeatCount(2, false), true},
			{"repeat-forever", ui.AnimationSpring.RepeatForever(true), true},
			{"chained-timing", ui.InteractiveSpringAnimation(0.2, 0.8, 0).Delay(0.05).Speed(1.5).RepeatCount(2, false), true},
			{"none-delay", ui.AnimationNone.Delay(0.1), false},
			{"none-speed", ui.AnimationNone.Speed(2.0), false},
			{"none-repeat-count", ui.AnimationNone.RepeatCount(2, true), false},
			{"none-repeat-forever", ui.AnimationNone.RepeatForever(true), false},
		} {
			var active bool
			var readErr error
			if err := host.WithAnimation(tc.animation, func() {
				active, readErr = current()
				state.Set(state.Get() + 1)
			}); err != nil {
				return fmt.Errorf("%s transaction: %w", tc.name, err)
			}
			if readErr != nil || active != tc.wantAnim {
				return fmt.Errorf("%s transaction active=%t (want %t), err=%v", tc.name, active, tc.wantAnim, readErr)
			}
		}

		for _, tc := range []struct {
			name      string
			animation ui.Animation
		}{
			{"negative-delay", ui.AnimationDefault.Delay(-0.1)},
			{"nan-delay", ui.AnimationDefault.Delay(math.NaN())},
			{"zero-speed", ui.AnimationDefault.Speed(0)},
			{"negative-speed", ui.AnimationDefault.Speed(-1)},
			{"negative-repeat", ui.AnimationDefault.RepeatCount(-1, true)},
			{"invalid-interactive-spring", ui.InteractiveSpringAnimation(0, 0.8, 0)},
		} {
			if err := host.WithAnimation(tc.animation, func() {}); err == nil {
				return fmt.Errorf("%s: expected error, got nil", tc.name)
			}
		}
		return nil
	})
}
