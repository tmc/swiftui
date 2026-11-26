//go:build darwin && arm64

package avkit

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/avkitbind"
	"github.com/tmc/swiftui/internal/mainthread"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// VideoPlayer presents a native AVPlayer in SwiftUI. Construct, render,
// and close it on the macOS main thread.
type VideoPlayer struct {
	player  objc.ID
	overlay swiftui.Viewable
	closed  bool
}

var loadAVFoundation = sync.OnceValue(func() error {
	_, err := purego.Dlopen("/System/Library/Frameworks/AVFoundation.framework/AVFoundation", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	return err
})

const avkitFramework = "/System/Library/Frameworks/AVKit.framework/AVKit"

var loadAVKit = sync.OnceValue(func() error {
	_, err := purego.Dlopen(avkitFramework, purego.RTLD_NOW|purego.RTLD_LOCAL)
	return err
})

// NewVideoPlayer presents player using native playback controls. It retains
// player until Close. A zero player presents an empty video player.
func NewVideoPlayer(player objc.ID) (*VideoPlayer, error) {
	return NewVideoPlayerWithOverlay(player, nil)
}

// NewVideoPlayerWithOverlay places overlay between the video and playback
// controls. It retains player until Close.
func NewVideoPlayerWithOverlay(player objc.ID, overlay swiftui.Viewable) (*VideoPlayer, error) {
	if !mainthread.OnMain() {
		return nil, swiftui.ErrMainThread
	}
	if player != 0 {
		if err := loadAVFoundation(); err != nil {
			return nil, fmt.Errorf("avkit: load AVFoundation: %w", err)
		}
		if !objc.Send[bool](player, objc.RegisterName("isKindOfClass:"), objc.ID(objc.GetClass("AVPlayer"))) {
			return nil, fmt.Errorf("avkit: video player requires an AVPlayer object")
		}
		player.Send(objc.RegisterName("retain"))
	}
	return &VideoPlayer{player: player, overlay: overlay}, nil
}

// Close releases this wrapper's reference to the player. Views already
// materialized by SwiftUI retain their own player until SwiftUI discards them.
func (p *VideoPlayer) Close() error {
	if !mainthread.OnMain() {
		return swiftui.ErrMainThread
	}
	if p == nil || p.closed {
		return nil
	}
	p.closed = true
	p.player.Send(objc.RegisterName("release"))
	p.player = 0
	p.overlay = nil
	return nil
}

// View returns a SwiftUI view that renders p.
func (p *VideoPlayer) View() swiftui.View {
	return viewcore.NewView[swiftui.View](p.materialize)
}

func (p *VideoPlayer) materialize(s *viewcore.Scope) (swiftuibind.View, error) {
	if !mainthread.OnMain() {
		return nil, swiftui.ErrMainThread
	}
	if p == nil || p.closed {
		return nil, swiftgo.ErrClosed
	}
	// The Swift overlay resolves its AVPlayerView superclass from AVKit.
	if err := loadAVKit(); err != nil {
		return nil, fmt.Errorf("avkit: load AVKit: %w", err)
	}
	host := s.SwiftLibrary()
	rt, err := host.Runtime()
	if err != nil {
		return nil, err
	}
	kit, err := avkitbind.Open(swiftgo.WithRuntime(rt))
	if err != nil {
		return nil, err
	}
	defer kit.Close()

	var player *avkitbind.AVPlayer
	if p.player != 0 {
		typ, err := kit.AVPlayer().SwiftType()
		if err != nil {
			return nil, err
		}
		handle := p.player
		owned, err := kit.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
			return typ.Copy(dst, unsafe.Pointer(&handle))
		})
		if err != nil {
			return nil, err
		}
		player, err = kit.AVPlayer().AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		defer player.Close()
	}

	var result swiftuibind.View
	if p.overlay == nil {
		view, err := kit.VideoPlayerEmptyView().NewPlayer(player)
		if err != nil {
			return nil, err
		}
		defer view.Close()
		result = view
	} else {
		overlay, err := viewcore.MaterializeView(s, p.overlay)
		if err != nil {
			return nil, err
		}
		view, err := kit.VideoPlayer().NewPlayerVideoOverlay(player, avkitbind.ValueBuilder[swiftuibind.View]{Fallback: overlay})
		if err != nil {
			return nil, err
		}
		defer view.Close()
		result = view
	}
	// The host erases views using its own library, so copy the concrete
	// Swift value into the host library before closing the AVKit handle.
	src := result.SwiftValue()
	typ := src.Type()
	val, err := host.NewValue(typ, func(dst unsafe.Pointer) error {
		return src.Borrow(func(ptr unsafe.Pointer) error { return typ.Copy(dst, ptr) })
	})
	if err != nil {
		return nil, err
	}
	s.Track(val)
	return viewcore.SwiftValue{Value: val}, nil
}
