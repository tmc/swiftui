//go:build darwin && arm64

package pure

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/pure/internal/spritekitbind"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// SpriteView presents a SpriteKit scene in SwiftUI. Call its constructors
// and Close on the macOS main thread.
type SpriteView struct {
	scene, transition objc.ID
	paused            bool
	framesPerSecond   int32
}

var loadSpriteKit = sync.OnceValue(func() error {
	_, err := purego.Dlopen("/System/Library/Frameworks/SpriteKit.framework/SpriteKit", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	return err
})

// NewSpriteView presents scene at 60 frames per second. It retains scene
// until Close.
func NewSpriteView(scene objc.ID) (*SpriteView, error) {
	return newSpriteView(scene, 0, false, 60)
}

// NewSpriteViewWithTransition uses transition when presenting scene. A zero
// transition uses SpriteKit's default. It retains both objects until Close.
func NewSpriteViewWithTransition(scene, transition objc.ID) (*SpriteView, error) {
	return newSpriteView(scene, transition, false, 60)
}

// NewSpriteViewWithOptions sets the initial pause state and preferred frame
// rate. It retains scene until Close.
func NewSpriteViewWithOptions(scene objc.ID, paused bool, framesPerSecond int32) (*SpriteView, error) {
	return newSpriteView(scene, 0, paused, framesPerSecond)
}

func newSpriteView(scene, transition objc.ID, paused bool, framesPerSecond int32) (*SpriteView, error) {
	if !onAppMainThread() {
		return nil, ErrMainThread
	}
	if err := loadSpriteKit(); err != nil {
		return nil, fmt.Errorf("pure: load SpriteKit: %w", err)
	}
	isKind := objc.RegisterName("isKindOfClass:")
	if scene == 0 || !objc.Send[bool](scene, isKind, objc.GetClass("SKScene")) {
		return nil, fmt.Errorf("pure: sprite view requires an SKScene object")
	}
	if transition != 0 && !objc.Send[bool](transition, isKind, objc.GetClass("SKTransition")) {
		return nil, fmt.Errorf("pure: sprite view transition requires an SKTransition object")
	}
	retain := objc.RegisterName("retain")
	scene.Send(retain)
	transition.Send(retain)
	return &SpriteView{scene, transition, paused, framesPerSecond}, nil
}

// Close releases the wrapper's objects. Materialized SwiftUI views retain
// their own references until SwiftUI discards them. Close is idempotent.
func (v *SpriteView) Close() error {
	if !onAppMainThread() {
		return ErrMainThread
	}
	if v == nil || v.scene == 0 {
		return nil
	}
	release := objc.RegisterName("release")
	v.scene.Send(release)
	v.transition.Send(release)
	v.scene, v.transition = 0, 0
	return nil
}

func (v *SpriteView) view() View { return View{build: v.materialize} }

func (v *SpriteView) materialize(s *Scope) (swiftui.View, error) {
	if !onAppMainThread() {
		return nil, ErrMainThread
	}
	if v == nil || v.scene == 0 {
		return nil, swiftgo.ErrClosed
	}
	host := s.lib.SwiftLibrary()
	rt, err := host.Runtime()
	if err != nil {
		return nil, err
	}
	kit, err := spritekitbind.Open(swiftgo.WithRuntime(rt))
	if err != nil {
		return nil, err
	}
	defer kit.Close()
	scene, err := adoptSpriteObject(kit.SwiftLibrary(), v.scene, kit.SKScene().SwiftType, kit.SKScene().AdoptSwiftValue)
	if err != nil {
		return nil, err
	}
	defer scene.Close()

	var transition *spritekitbind.SKTransition
	if v.transition != 0 {
		transition, err = adoptSpriteObject(kit.SwiftLibrary(), v.transition, kit.SKTransition().SwiftType, kit.SKTransition().AdoptSwiftValue)
		if err != nil {
			return nil, err
		}
		defer transition.Close()
	}
	view := kit.SpriteView().NewSceneTransitionIsPausedPreferredFramesPerSecond(scene, transition, v.paused, int(v.framesPerSecond))
	if err := kit.Err(); err != nil {
		return nil, err
	}
	defer view.Close()

	src := view.SwiftValue()
	typ := src.Type()
	val, err := host.NewValue(typ, func(dst unsafe.Pointer) error {
		return src.Borrow(func(ptr unsafe.Pointer) error { return typ.Copy(dst, ptr) })
	})
	if err != nil {
		return nil, err
	}
	s.Track(val)
	return swiftValue{val}, nil
}

func adoptSpriteObject[T any](lib *swiftgo.Library, handle objc.ID, swiftType func() (swiftruntime.Type, error), adopt func(*swiftgo.Value) (T, error)) (T, error) {
	var zero T
	typ, err := swiftType()
	if err != nil {
		return zero, err
	}
	owned, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		return typ.Copy(dst, unsafe.Pointer(&handle))
	})
	if err != nil {
		return zero, err
	}
	value, err := adopt(owned)
	if err != nil {
		owned.Close()
		return zero, err
	}
	return value, nil
}
