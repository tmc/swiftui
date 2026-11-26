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
		return nil, lib.Err()
	}
	defer value.Close()
	return call(value)
}

// BackForwardNavigationGestures sets whether users can swipe through navigation history.
func BackForwardNavigationGestures(behavior Behavior) swiftui.Modifier {
	return webViewModifier(func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
		presets := lib.WebViewBackForwardNavigationGesturesBehavior()
		return behaviorValue(lib, behavior, presets.Automatic, presets.Enabled, presets.Disabled, func(value *webpagebind.WebViewBackForwardNavigationGesturesBehavior) (*webpagebind.SwiftOpaqueValue, error) {
			return lib.WebViewBackForwardNavigationGestures(base, value)
		})
	})
}

// MagnificationGestures sets whether users can zoom with gestures.
func MagnificationGestures(behavior Behavior) swiftui.Modifier {
	return webViewModifier(func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
		presets := lib.WebViewMagnificationGesturesBehavior()
		return behaviorValue(lib, behavior, presets.Automatic, presets.Enabled, presets.Disabled, func(value *webpagebind.WebViewMagnificationGesturesBehavior) (*webpagebind.SwiftOpaqueValue, error) {
			return lib.WebViewMagnificationGestures(base, value)
		})
	})
}

// LinkPreviews sets whether users can preview links.
func LinkPreviews(behavior Behavior) swiftui.Modifier {
	return webViewModifier(func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
		presets := lib.WebViewLinkPreviewBehavior()
		return behaviorValue(lib, behavior, presets.Automatic, presets.Enabled, presets.Disabled, func(value *webpagebind.WebViewLinkPreviewBehavior) (*webpagebind.SwiftOpaqueValue, error) {
			return lib.WebViewLinkPreviews(base, value)
		})
	})
}

// ElementFullscreenBehavior sets whether web elements can enter fullscreen.
func ElementFullscreenBehavior(behavior Behavior) swiftui.Modifier {
	return webViewModifier(func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
		presets := lib.WebViewElementFullscreenBehavior()
		return behaviorValue(lib, behavior, presets.Automatic, presets.Enabled, presets.Disabled, func(value *webpagebind.WebViewElementFullscreenBehavior) (*webpagebind.SwiftOpaqueValue, error) {
			return lib.WebViewElementFullscreenBehaviorWebViewElementFullscreenBehavior(base, value)
		})
	})
}

// TextSelection sets whether users can select text in the web view.
func TextSelection(enabled bool) swiftui.Modifier {
	return webViewModifier(func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
		stem := "$s7SwiftUI25DisabledTextSelectabilityV"
		if enabled {
			stem = "$s7SwiftUI24EnabledTextSelectabilityV"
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
func ContentBackground(visibility Visibility) swiftui.Modifier {
	return webViewModifier(func(lib *webpagebind.Library, base viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error) {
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
		defer value.Close()
		native, err := lib.Visibility().AdoptSwiftValue(value)
		if err != nil {
			return nil, err
		}
		return lib.WebViewContentBackground(base, native)
	})
}

func webViewModifier(call func(*webpagebind.Library, viewcore.SwiftValue) (*webpagebind.SwiftOpaqueValue, error)) swiftui.Modifier {
	return func(view swiftui.View) swiftui.View {
		return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
			if !swiftgo.MacOSAtLeast(26, 0) {
				return nil, swiftgo.ErrUnavailable
			}
			root, err := viewcore.MaterializeView(s, view)
			if err != nil {
				return nil, err
			}
			rt, err := s.SwiftLibrary().Runtime()
			if err != nil {
				return nil, err
			}
			lib, err := webpagebind.OpenPath(webPageViewImage, swiftgo.WithRuntime(rt))
			if err != nil {
				return nil, err
			}
			defer lib.Close()
			base, err := viewcore.CopySwiftValue(lib.SwiftLibrary(), root.SwiftValue())
			if err != nil {
				return nil, err
			}
			defer base.Close()
			out, err := call(lib, viewcore.SwiftValue{Value: base})
			if err != nil {
				return nil, fmt.Errorf("webkit: apply WebView modifier: %w", err)
			}
			defer out.Close()
			value, err := viewcore.CopySwiftValue(s.SwiftLibrary(), out.SwiftValue())
			if err != nil {
				return nil, err
			}
			s.Track(value)
			return viewcore.SwiftValue{Value: value}, nil
		})
	}
}
