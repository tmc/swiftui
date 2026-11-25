//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func ExerciseScrollPositionOwnership() error {
	lib, err := swiftuibind.Open()
	if err != nil {
		return err
	}
	defer lib.Close()
	sharedApplication()
	before := swiftclosure.EscapingContextsLive()
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer func() {
		if pool != 0 {
			pool.Send(objc.RegisterName("drain"))
		}
	}()

	offset := NewStateFunc(40.0, nil)
	host, err := newHostWithLib(lib, func() Viewable {
		return ScrollViewPosition(offset, ScrollView(Text("Tall content").FrameSize(160, 1200)))
	})
	if err != nil {
		return err
	}
	defer host.Close()
	key := scrollPositionKey{host, offset}
	active, ok := scrollPositions.Load(key)
	if !ok {
		return fmt.Errorf("missing active scroll position")
	}
	position := active.(*scrollPositionState)
	original := position.value
	copy, err := original.Clone()
	if err != nil {
		return fmt.Errorf("copy owned position after seed scope closed: %w", err)
	}
	defer copy.Close()
	initial := position.applied
	offset.Set(40)
	if _, err := host.RenderIfDirty(); err != nil {
		return err
	}
	if position.applied == initial || position.value != original {
		return fmt.Errorf("repeat request did not mutate stable position")
	}
	if err := host.Close(); err != nil {
		return err
	}
	if _, ok := scrollPositions.Load(key); ok || !original.Closed() || copy.Closed() {
		return fmt.Errorf("host teardown did not release its original position")
	}
	pool.Send(objc.RegisterName("drain"))
	pool = 0
	if got := swiftclosure.EscapingContextsLive(); got != before {
		return fmt.Errorf("live Swift closure contexts after host teardown = %d, want %d", got, before)
	}
	return nil
}
