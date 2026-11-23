//go:build darwin && arm64

package pure_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tmc/swiftgo"
	ui "github.com/tmc/swiftui/pure"
	swiftuibind "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

func TestDynamicViewChannelLifetime(t *testing.T) {
	runOnMain(t, func() error {
		count := ui.NewState(0)
		name := ui.NewState("original")
		var renders []int
		dynamic := ui.DynamicView(count, func(value int) ui.Viewable {
			renders = append(renders, value)
			return ui.VStack(ui.Textf("Count %d", value), ui.TextField("Name", name.Binding()))
		})
		host, err := ui.NewHost(nil, func() ui.Viewable { return dynamic })
		if err != nil {
			return err
		}
		defer host.Close()
		view, err := hostingView(host)
		if err != nil {
			return err
		}
		send(view, "layoutSubtreeIfNeeded")
		fields := findViews(view, "NSTextField")
		if len(fields) != 1 {
			return fmt.Errorf("initial native text field count = %d", len(fields))
		}
		field := fields[0]
		wake := make(chan struct{}, 1)
		host.SetOnDirty(func() {
			select {
			case wake <- struct{}{}:
			default:
			}
		})
		input := make(chan int)
		host.BindChan(input, count)
		for i := 1; i <= 6; i++ {
			select {
			case input <- i:
			case <-time.After(time.Second):
				return fmt.Errorf("channel did not accept %d", i)
			}
			select {
			case <-wake:
			case <-time.After(time.Second):
				return fmt.Errorf("state %d did not schedule a render", i)
			}
			before := len(renders)
			if rendered, err := host.RenderIfDirty(); !rendered || err != nil {
				return fmt.Errorf("render %d = %v, %v", i, rendered, err)
			}
			if len(renders) != before+1 || renders[before] != i {
				return fmt.Errorf("state delivered out of order: %v", renders)
			}
			if !contains(findViews(view, "NSTextField"), field) {
				return fmt.Errorf("native text field changed identity at %d", i)
			}
		}
		if err := host.Close(); err != nil {
			return err
		}
		select {
		case input <- 7:
			return fmt.Errorf("closed host still receiving channel input")
		default:
		}
		count.Set(8)
		if _, err := host.RenderIfDirty(); !errors.Is(err, swiftgo.ErrClosed) {
			return fmt.Errorf("closed host render: %v", err)
		}
		select {
		case <-wake:
			return fmt.Errorf("closed host scheduled another render")
		default:
		}
		return nil
	})
}

type dynamicTestKey int

func (dynamicTestKey) String() string { return "same display string" }

func TestAnimatedDynamicViewKey(t *testing.T) {
	runOnMain(t, func() error {
		key := ui.NewState(dynamicTestKey(0))
		other := ui.NewState(0)
		name := ui.NewState("original")
		dynamic := ui.AnimatedDynamicView(key, ui.TransitionOpacity, func(dynamicTestKey) ui.View {
			return ui.TextField("Name", name.Binding())
		})
		host, err := ui.NewHost(nil, func() ui.Viewable {
			return ui.VStack(ui.Textf("Other %d", other.Get()), dynamic)
		})
		if err != nil {
			return err
		}
		defer host.Close()
		view, err := hostingView(host)
		if err != nil {
			return err
		}
		send(view, "layoutSubtreeIfNeeded")
		fields := findViews(view, "NSTextField")
		if len(fields) != 1 {
			return fmt.Errorf("initial native text field count = %d", len(fields))
		}
		field := fields[0]
		send(field, "retain")
		defer send(field, "release")
		other.Set(1)
		if err := host.Render(); err != nil {
			return err
		}
		if !contains(findViews(view, "NSTextField"), field) {
			return fmt.Errorf("unchanged SwiftUI ID replaced its native field")
		}
		key.Set(dynamicTestKey(1))
		if err := host.Render(); err != nil {
			return err
		}
		fields = findViews(view, "NSTextField")
		if len(fields) != 1 || fields[0] == field {
			return fmt.Errorf("changed SwiftUI ID did not replace its native field: %v", fields)
		}
		return nil
	})
}

func TestAnimatedDynamicViewTransitions(t *testing.T) {
	for _, test := range []struct {
		name       string
		transition ui.Transition
	}{
		{"slide", ui.TransitionSlide},
		{"opacity", ui.TransitionOpacity},
		{"move", ui.TransitionMove},
		{"scale", ui.TransitionScale},
		{"push", ui.TransitionPush},
	} {
		t.Run(test.name, func(t *testing.T) {
			runOnMain(t, func() error {
				state := ui.NewState(1.0)
				host, err := ui.NewHost(nil, func() ui.Viewable {
					return ui.AnimatedDynamicView(state, test.transition, func(value float64) ui.View {
						return ui.Textf("Value %.1f", value)
					})
				})
				if err != nil {
					return err
				}
				defer host.Close()
				state.Set(2)
				return host.Render()
			})
		})
	}
}

func TestAnimatedDynamicViewByValue(t *testing.T) {
	runOnMain(t, func() error {
		intValue := ui.NewState(0)
		doubleValue := ui.NewState(1.0)
		number := ui.AnimatedDynamicViewByValue(intValue, ui.TransitionScale, func(value int) ui.View {
			return ui.Textf("%d", value)
		})
		halo := ui.AnimatedDynamicViewByValue(doubleValue, ui.TransitionOpacity, func(value float64) ui.View {
			return ui.Textf("%.2f", value)
		})
		lib := swiftuibind.Default()
		if err := lib.Err(); err != nil {
			return err
		}
		scope := ui.NewScope(lib)
		defer scope.Close()
		for _, test := range []struct {
			view ui.View
			want string
		}{{number, "Swift.Int"}, {halo, "Swift.Double"}} {
			value, err := test.view.Materialize(scope)
			if err != nil {
				return err
			}
			typ, err := value.SwiftType()
			if err != nil {
				return err
			}
			if got := typ.Name(); !strings.Contains(got, "IDView<") || !strings.Contains(got, ", "+test.want+">") {
				return fmt.Errorf("native identity type %q does not contain %s", got, test.want)
			}
		}
		host, err := ui.NewHost(nil, func() ui.Viewable { return ui.ZStack(number, halo) })
		if err != nil {
			return err
		}
		defer host.Close()
		for _, step := range []struct {
			number int
			halo   float64
		}{{1, 1.04}, {0, 1}} {
			err := host.WithAnimation(ui.EaseInOut(), func() {
				intValue.Set(step.number)
				doubleValue.Set(step.halo)
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
}
