//go:build darwin && arm64

package webkit

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
	"github.com/tmc/swiftui/internal/webpagebind"
)

// Behavior selects a WebKit feature's default or explicitly enables or disables it.
type Behavior uint8

const (
	BehaviorAutomatic Behavior = iota
	BehaviorEnabled
	BehaviorDisabled
)

// Visibility controls whether WebKit draws its content background.
type Visibility uint8

const (
	VisibilityAutomatic Visibility = iota
	VisibilityVisible
	VisibilityHidden
)

type webViewValue interface {
	SwiftValue() *swiftgo.Value
	Close() error
}

func behaviorValue[V webViewValue](lib *webpagebind.Library, behavior Behavior, automatic, enabled, disabled func() V, call func(V) (*webpagebind.SwiftOpaqueValue, error)) (*webpagebind.SwiftOpaqueValue, error) {
	var value V
	switch behavior {
	case BehaviorAutomatic:
		value = automatic()
	case BehaviorEnabled:
		value = enabled()
	case BehaviorDisabled:
		value = disabled()
	default:
		return nil, fmt.Errorf("webkit: invalid behavior %d", behavior)
	}
	if value.SwiftValue() == nil {
		return nil, nonNilErr(lib.Err(), swiftgo.ErrClosed)
	}
	defer value.Close()
	return call(value)
}

// BackForwardGestures sets whether users can swipe through navigation history.
// Requires macOS 26.
func BackForwardGestures(behavior Behavior) swiftui.Modifier {
	return webViewModifier("BackForwardGestures", func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
		presets := lib.WebViewBackForwardNavigationGesturesBehavior()
		return behaviorValue(lib, behavior, presets.Automatic, presets.Enabled, presets.Disabled, func(value *webpagebind.WebViewBackForwardNavigationGesturesBehavior) (*webpagebind.SwiftOpaqueValue, error) {
			return lib.WebViewBackForwardNavigationGestures(base, value)
		})
	})
}

// MagnificationGestures sets whether users can zoom with gestures.
// Requires macOS 26.
func MagnificationGestures(behavior Behavior) swiftui.Modifier {
	return webViewModifier("MagnificationGestures", func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
		presets := lib.WebViewMagnificationGesturesBehavior()
		return behaviorValue(lib, behavior, presets.Automatic, presets.Enabled, presets.Disabled, func(value *webpagebind.WebViewMagnificationGesturesBehavior) (*webpagebind.SwiftOpaqueValue, error) {
			return lib.WebViewMagnificationGestures(base, value)
		})
	})
}

// LinkPreviews sets whether users can preview links.
// Requires macOS 26.
func LinkPreviews(behavior Behavior) swiftui.Modifier {
	return webViewModifier("LinkPreviews", func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
		presets := lib.WebViewLinkPreviewBehavior()
		return behaviorValue(lib, behavior, presets.Automatic, presets.Enabled, presets.Disabled, func(value *webpagebind.WebViewLinkPreviewBehavior) (*webpagebind.SwiftOpaqueValue, error) {
			return lib.WebViewLinkPreviews(base, value)
		})
	})
}

// ElementFullscreen sets whether web elements can enter fullscreen.
// Requires macOS 26.
func ElementFullscreen(behavior Behavior) swiftui.Modifier {
	return webViewModifier("ElementFullscreen", func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
		presets := lib.WebViewElementFullscreenBehavior()
		return behaviorValue(lib, behavior, presets.Automatic, presets.Enabled, presets.Disabled, func(value *webpagebind.WebViewElementFullscreenBehavior) (*webpagebind.SwiftOpaqueValue, error) {
			return lib.WebViewElementFullscreenBehaviorWebViewElementFullscreenBehavior(base, value)
		})
	})
}

// TextSelection sets whether users can select text in the web view.
// BehaviorAutomatic leaves SwiftUI's default unchanged.
// Requires macOS 26.
func TextSelection(behavior Behavior) swiftui.Modifier {
	if behavior == BehaviorAutomatic {
		return func(view swiftui.View) swiftui.View {
			return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
				if !swiftui.Available(swiftui.FeatureWebPage) {
					return nil, fmt.Errorf("webkit: TextSelection: %w", swiftui.ErrUnavailable)
				}
				return viewcore.MaterializeView(s, view)
			})
		}
	}
	return webViewModifier("TextSelection", func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
		var stem string
		switch behavior {
		case BehaviorEnabled:
			stem = "$s7SwiftUI24EnabledTextSelectabilityV"
		case BehaviorDisabled:
			stem = "$s7SwiftUI25DisabledTextSelectabilityV"
		default:
			return nil, fmt.Errorf("webkit: invalid behavior %d", behavior)
		}
		value, err := lib.SwiftLibrary().CallDirectValue(swiftcall.Plan{Symbol: stem + "ACycfC"}, stem+"Ma", 0)
		if err != nil {
			return nil, err
		}
		defer value.Close()
		return lib.WebViewTextSelection(base, viewcore.SwiftValue{Value: value})
	})
}

// ContentBackground sets the visibility of the web view's content background.
// Requires macOS 26.
func ContentBackground(visibility Visibility) swiftui.Modifier {
	return webViewModifier("ContentBackground", func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
		if visibility > VisibilityHidden {
			return nil, fmt.Errorf("webkit: invalid visibility %d", visibility)
		}
		typ, err := lib.Visibility().SwiftType()
		if err != nil {
			return nil, err
		}
		value, err := lib.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
			return typ.InjectEnumTag(dst, uint32(visibility))
		})
		if err != nil {
			return nil, err
		}
		native, err := lib.Visibility().AdoptSwiftValue(value)
		if err != nil {
			value.Close()
			return nil, err
		}
		defer native.Close()
		return lib.WebViewContentBackground(base, native)
	})
}

func webViewModifier(name string, call func(*webpagebind.Library, viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error)) swiftui.Modifier {
	return func(view swiftui.View) swiftui.View {
		return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
			if !swiftui.Available(swiftui.FeatureWebPage) {
				return nil, fmt.Errorf("webkit: %s: %w", name, swiftui.ErrUnavailable)
			}
			root, err := viewcore.MaterializeView(s, view)
			if err != nil {
				return nil, err
			}
			rt, err := s.SwiftLibrary().Runtime()
			if err != nil {
				return nil, fmt.Errorf("webkit: %s: %w", name, err)
			}
			lib, err := webpagebind.OpenPath(webPageViewImage, swiftgo.WithRuntime(rt))
			if err != nil {
				return nil, fmt.Errorf("webkit: %s: %w", name, err)
			}
			defer lib.Close()
			base, err := viewcore.CopySwiftValue(lib.SwiftLibrary(), root.SwiftValue())
			if err != nil {
				return nil, fmt.Errorf("webkit: %s: %w", name, err)
			}
			defer base.Close()
			out, err := call(lib, viewcore.SwiftValue{Value: base})
			if err != nil {
				return nil, fmt.Errorf("webkit: %s: %w", name, err)
			}
			defer out.Close()
			value, err := viewcore.CopySwiftValue(s.SwiftLibrary(), out.SwiftValue())
			if err != nil {
				return nil, fmt.Errorf("webkit: %s: %w", name, err)
			}
			s.Track(value)
			return viewcore.SwiftValue{Value: value}, nil
		})
	}
}
