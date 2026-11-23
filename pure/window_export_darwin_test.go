//go:build darwin && arm64

package pure

import (
	"errors"
	"fmt"

	"github.com/ebitengine/purego/objc"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// ExerciseWindowLifetime is a test-only entry point for the main-thread
// harness in the external test package.
func ExerciseWindowLifetime() error {
	lib, err := swiftui.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	if sharedApplication() == 0 {
		return fmt.Errorf("get AppKit application")
	}
	delegate, err := windowDelegate()
	if err != nil {
		return err
	}

	var previous uintptr
	for i := 0; i < 12; i++ {
		id, err := exerciseWindow(previous)
		if err != nil {
			return fmt.Errorf("window %d: %w", i, err)
		}
		if id <= previous {
			return fmt.Errorf("window %d reused route %d", i, id)
		}
		previous = id
	}
	again, err := windowDelegate()
	if err != nil {
		return err
	}
	if again != delegate {
		return fmt.Errorf("window delegate class changed")
	}
	return nil
}

func exerciseWindow(previous uintptr) (id uintptr, err error) {
	host, err := NewHost(nil, func() Viewable { return Text("test window") })
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, host.Close()) }()
	window, err := newWindow("Window lifetime", swiftui.CGSize{Width: 100, Height: 100}, host)
	if err != nil {
		return 0, err
	}
	defer window.Send(objc.RegisterName("release"))
	defer window.Send(objc.RegisterName("close"))
	window.Send(objc.RegisterName("orderFront:"), objc.ID(0))
	if !objc.Send[bool](window, objc.RegisterName("isVisible")) {
		return 0, fmt.Errorf("AppKit window never became visible")
	}

	route, err := attachWindowRender(host)
	if err != nil {
		return 0, err
	}
	id = host.windowRenderID
	host.MarkDirty()
	renderWindow(previous)
	if !host.Dirty() {
		return 0, fmt.Errorf("stale callback rendered replacement host")
	}
	renderWindow(id)
	if route.err != nil || host.Dirty() {
		return 0, fmt.Errorf("active callback did not render: %v", route.err)
	}
	// Queue another callback immediately before closing. Recheck the route
	// synchronously so the result does not depend on run-loop scheduling.
	host.MarkDirty()
	window.Send(objc.RegisterName("orderOut:"), objc.ID(0))
	if err := host.Close(); err != nil {
		return 0, err
	}
	if _, ok := windowRenders.Load(id); ok || host.onDirty.Load() != nil {
		return 0, fmt.Errorf("closed host still registered")
	}
	renderWindow(id)
	if route.err != nil {
		return 0, fmt.Errorf("callback entered closed host: %w", route.err)
	}
	return id, nil
}
