//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

func materializeStaticIndirect(s *Scope, typ swiftruntime.Type, symbol string) (*swiftgo.Value, error) {
	lib := s.lib.SwiftLibrary()
	call, err := lib.Bind(swiftcall.Plan{Symbol: symbol, IndirectResult: true})
	if err != nil {
		return nil, err
	}
	return lib.NewValue(typ, func(dst unsafe.Pointer) error {
		_, err := call.Execute(0, uintptr(dst), nil)
		return err
	})
}

// ToolbarRole selects a semantic role for a macOS toolbar.
type ToolbarRole uint8

const (
	ToolbarRoleAutomatic ToolbarRole = iota
	ToolbarRoleEditor
)

func (r ToolbarRole) symbol() string {
	switch r {
	case ToolbarRoleEditor:
		return "$s7SwiftUI11ToolbarRoleV6editorACvgZ"
	default:
		return "$s7SwiftUI11ToolbarRoleV9automaticACvgZ"
	}
}

// ToolbarRole configures the semantic role of the toolbar associated with v.
func (v View) ToolbarRole(role ToolbarRole) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		ns := s.lib.ToolbarRole()
		typ, err := ns.SwiftType()
		if err != nil {
			return nil, err
		}
		owned, err := materializeStaticIndirect(s, typ, role.symbol())
		if err != nil {
			return nil, fmt.Errorf("swiftui: ToolbarRole: %w", err)
		}
		val, err := ns.AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		s.Track(val)
		out, err := s.lib.ToolbarRoleToolbarRole(inner, val)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ToolbarRole: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// PointerStyle selects a macOS pointer appearance when hovering over a view.
type PointerStyle uint8

const (
	PointerStyleDefault PointerStyle = iota
	PointerStyleLink
	PointerStyleGrabIdle
	PointerStyleGrabActive
	PointerStyleHorizontalText
	PointerStyleVerticalText
	PointerStyleZoomIn
	PointerStyleZoomOut
)

func (p PointerStyle) symbol() string {
	switch p {
	case PointerStyleLink:
		return "$s7SwiftUI12PointerStyleV4linkACvgZ"
	case PointerStyleGrabIdle:
		return "$s7SwiftUI12PointerStyleV8grabIdleACvgZ"
	case PointerStyleGrabActive:
		return "$s7SwiftUI12PointerStyleV10grabActiveACvgZ"
	case PointerStyleHorizontalText:
		return "$s7SwiftUI12PointerStyleV14horizontalTextACvgZ"
	case PointerStyleVerticalText:
		return "$s7SwiftUI12PointerStyleV12verticalTextACvgZ"
	case PointerStyleZoomIn:
		return "$s7SwiftUI12PointerStyleV6zoomInACvgZ"
	case PointerStyleZoomOut:
		return "$s7SwiftUI12PointerStyleV7zoomOutACvgZ"
	default:
		return "$s7SwiftUI12PointerStyleV7defaultACvgZ"
	}
}

// PointerStyle sets the pointer style displayed when the pointer hovers over v.
func (v View) PointerStyle(style PointerStyle) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		ns := s.lib.PointerStyle()
		typ, err := ns.SwiftType()
		if err != nil {
			return nil, err
		}
		owned, err := materializeStaticIndirect(s, typ, style.symbol())
		if err != nil {
			return nil, fmt.Errorf("swiftui: PointerStyle: %w", err)
		}
		val, err := ns.AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		s.Track(val)
		out, err := s.lib.PointerStylePointerStyle(inner, val)
		if err != nil {
			return nil, fmt.Errorf("swiftui: PointerStyle: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// SubmitLabel selects the submit action label for text controls.
type SubmitLabel uint8

const (
	SubmitLabelDone SubmitLabel = iota
	SubmitLabelGo
	SubmitLabelSend
	SubmitLabelJoin
	SubmitLabelRoute
	SubmitLabelSearch
	SubmitLabelReturn
	SubmitLabelNext
	SubmitLabelContinue
)

func (l SubmitLabel) symbol() string {
	switch l {
	case SubmitLabelGo:
		return "$s7SwiftUI11SubmitLabelV2goACvgZ"
	case SubmitLabelSend:
		return "$s7SwiftUI11SubmitLabelV4sendACvgZ"
	case SubmitLabelJoin:
		return "$s7SwiftUI11SubmitLabelV4joinACvgZ"
	case SubmitLabelRoute:
		return "$s7SwiftUI11SubmitLabelV5routeACvgZ"
	case SubmitLabelSearch:
		return "$s7SwiftUI11SubmitLabelV6searchACvgZ"
	case SubmitLabelReturn:
		return "$s7SwiftUI11SubmitLabelV6returnACvgZ"
	case SubmitLabelNext:
		return "$s7SwiftUI11SubmitLabelV4nextACvgZ"
	case SubmitLabelContinue:
		return "$s7SwiftUI11SubmitLabelV8continueACvgZ"
	default:
		return "$s7SwiftUI11SubmitLabelV4doneACvgZ"
	}
}

// SubmitLabel sets the submit action label for text inputs within v.
func (v View) SubmitLabel(label SubmitLabel) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		ns := s.lib.SubmitLabel()
		typ, err := ns.SwiftType()
		if err != nil {
			return nil, err
		}
		owned, err := materializeStaticIndirect(s, typ, label.symbol())
		if err != nil {
			return nil, fmt.Errorf("swiftui: SubmitLabel: %w", err)
		}
		val, err := ns.AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		s.Track(val)
		out, err := s.lib.SubmitLabelSubmitLabel(inner, val)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SubmitLabel: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// VerticalEdge selects the top or bottom edge for [View.SafeAreaInset].
type VerticalEdge uint8

const (
	VerticalEdgeTop VerticalEdge = iota
	VerticalEdgeBottom
)

func (e VerticalEdge) materialize(s *Scope) (*swiftuibind.VerticalEdge, error) {
	ns := s.lib.VerticalEdge()
	typ, err := ns.SwiftType()
	if err != nil {
		return nil, err
	}
	var tag uint32
	if e == VerticalEdgeBottom {
		tag = 1
	}
	owned, err := s.lib.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
		return typ.InjectEnumTag(dst, tag)
	})
	if err != nil {
		return nil, err
	}
	val, err := ns.AdoptSwiftValue(owned)
	if err != nil {
		owned.Close()
		return nil, err
	}
	s.Track(val)
	return val, nil
}

// HorizontalEdge selects the leading or trailing edge for [View.SafeAreaInsetHorizontal].
type HorizontalEdge uint8

const (
	HorizontalEdgeLeading HorizontalEdge = iota
	HorizontalEdgeTrailing
)

func (e HorizontalEdge) materialize(s *Scope) (*swiftuibind.HorizontalEdge, error) {
	ns := s.lib.HorizontalEdge()
	typ, err := ns.SwiftType()
	if err != nil {
		return nil, err
	}
	var tag uint32
	if e == HorizontalEdgeTrailing {
		tag = 1
	}
	owned, err := s.lib.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
		return typ.InjectEnumTag(dst, tag)
	})
	if err != nil {
		return nil, err
	}
	val, err := ns.AdoptSwiftValue(owned)
	if err != nil {
		owned.Close()
		return nil, err
	}
	s.Track(val)
	return val, nil
}

// SafeAreaInset shows content inset along a vertical safe area edge of v.
// A zero spacing uses SwiftUI's default spacing; negative or non-finite spacing
// returns an error during materialization.
func (v View) SafeAreaInset(edge VerticalEdge, alignment HorizontalAlignment, spacing float64, content Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if spacing < 0 || math.IsNaN(spacing) || math.IsInf(spacing, 0) {
			return nil, fmt.Errorf("swiftui: SafeAreaInset: invalid spacing %g", spacing)
		}
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		edgeVal, err := edge.materialize(s)
		if err != nil {
			return nil, err
		}
		alignVal, err := alignment.materialize(s)
		if err != nil {
			return nil, err
		}
		var cv View
		if content != nil {
			cv = content.view()
		}
		insetView, err := cv.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SafeAreaInset content: %w", err)
		}
		var spacingPtr *float64
		if spacing > 0 {
			sp := spacing
			spacingPtr = &sp
		}
		out, err := s.lib.SafeAreaInsetEdgeAlignmentSpacingContent(
			inner,
			edgeVal,
			alignVal,
			spacingPtr,
			swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: insetView},
		)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SafeAreaInset: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// SafeAreaInsetHorizontal shows content inset along a horizontal safe area edge of v.
// A zero spacing uses SwiftUI's default spacing; negative or non-finite spacing
// returns an error during materialization.
func (v View) SafeAreaInsetHorizontal(edge HorizontalEdge, alignment VerticalAlignment, spacing float64, content Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if spacing < 0 || math.IsNaN(spacing) || math.IsInf(spacing, 0) {
			return nil, fmt.Errorf("swiftui: SafeAreaInsetHorizontal: invalid spacing %g", spacing)
		}
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		edgeVal, err := edge.materialize(s)
		if err != nil {
			return nil, err
		}
		alignVal, err := alignment.materialize(s)
		if err != nil {
			return nil, err
		}
		var cv View
		if content != nil {
			cv = content.view()
		}
		insetView, err := cv.materialize(s)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SafeAreaInsetHorizontal content: %w", err)
		}
		var spacingPtr *float64
		if spacing > 0 {
			sp := spacing
			spacingPtr = &sp
		}
		out, err := s.lib.SafeAreaInsetEdgeAlignmentSpacingContentHorizontalEdgeVerticalAlignmentOptionalFloat64Closure(
			inner,
			edgeVal,
			alignVal,
			spacingPtr,
			swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: insetView},
		)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SafeAreaInsetHorizontal: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// ScrollBounceBehavior controls when scrollable views bounce past their content bounds.
type ScrollBounceBehavior uint8

const (
	ScrollBounceAutomatic ScrollBounceBehavior = iota
	ScrollBounceAlways
	ScrollBounceBasedOnSize
)

func (b ScrollBounceBehavior) symbol() string {
	switch b {
	case ScrollBounceAlways:
		return "$s7SwiftUI20ScrollBounceBehaviorV6alwaysACvgZ"
	case ScrollBounceBasedOnSize:
		return "$s7SwiftUI20ScrollBounceBehaviorV11basedOnSizeACvgZ"
	default:
		return "$s7SwiftUI20ScrollBounceBehaviorV9automaticACvgZ"
	}
}

// ScrollBounceBehavior configures bounce behavior for scrollable views within v.
// A zero axes value defaults to [AxisVertical].
func (v View) ScrollBounceBehavior(behavior ScrollBounceBehavior, axes AxisSet) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		ns := s.lib.ScrollBounceBehavior()
		typ, err := ns.SwiftType()
		if err != nil {
			return nil, err
		}
		owned, err := materializeStaticIndirect(s, typ, behavior.symbol())
		if err != nil {
			return nil, fmt.Errorf("swiftui: ScrollBounceBehavior: %w", err)
		}
		val, err := ns.AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		s.Track(val)
		if axes == 0 {
			axes = AxisVertical
		}
		out, err := s.lib.ScrollBounceBehaviorAxes(inner, val, axes.toBind())
		if err != nil {
			return nil, fmt.Errorf("swiftui: ScrollBounceBehavior: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// TextAlignment selects horizontal alignment for multiline text.
type TextAlignment uint8

const (
	TextAlignmentLeading TextAlignment = iota
	TextAlignmentCenter
	TextAlignmentTrailing
)

// MultilineTextAlignment sets the alignment of multiline text within v.
// An unknown alignment uses [TextAlignmentLeading].
func (v View) MultilineTextAlignment(alignment TextAlignment) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		ns := s.lib.TextAlignment()
		typ, err := ns.SwiftType()
		if err != nil {
			return nil, err
		}
		var tag uint32
		switch alignment {
		case TextAlignmentCenter:
			tag = 1
		case TextAlignmentTrailing:
			tag = 2
		default:
			tag = 0
		}
		owned, err := s.lib.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
			return typ.InjectEnumTag(dst, tag)
		})
		if err != nil {
			return nil, err
		}
		val, err := ns.AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		s.Track(val)
		out, err := s.lib.MultilineTextAlignmentTextAlignment(inner, val)
		if err != nil {
			return nil, fmt.Errorf("swiftui: MultilineTextAlignment: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// SymbolRenderingMode selects how SF Symbols render inside a view.
type SymbolRenderingMode uint8

const (
	SymbolRenderingMonochrome SymbolRenderingMode = iota
	SymbolRenderingMulticolor
	SymbolRenderingHierarchical
	SymbolRenderingPalette
)

func (m SymbolRenderingMode) symbol() string {
	switch m {
	case SymbolRenderingMulticolor:
		return "$s7SwiftUI19SymbolRenderingModeV10multicolorACvgZ"
	case SymbolRenderingHierarchical:
		return "$s7SwiftUI19SymbolRenderingModeV12hierarchicalACvgZ"
	case SymbolRenderingPalette:
		return "$s7SwiftUI19SymbolRenderingModeV7paletteACvgZ"
	default:
		return "$s7SwiftUI19SymbolRenderingModeV10monochromeACvgZ"
	}
}

// SymbolRenderingMode sets the rendering mode for SF Symbols within v.
func (v View) SymbolRenderingMode(mode SymbolRenderingMode) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		ns := s.lib.SymbolRenderingMode()
		typ, err := ns.SwiftType()
		if err != nil {
			return nil, err
		}
		owned, err := materializeStaticIndirect(s, typ, mode.symbol())
		if err != nil {
			return nil, fmt.Errorf("swiftui: SymbolRenderingMode: %w", err)
		}
		val, err := ns.AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		s.Track(val)
		out, err := s.lib.SymbolRenderingModeSymbolRenderingMode(inner, val)
		if err != nil {
			return nil, fmt.Errorf("swiftui: SymbolRenderingMode: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
