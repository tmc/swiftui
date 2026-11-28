//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Sheet presents content in a native SwiftUI sheet. SwiftUI writes false to
// presented when it dismisses the sheet.
func (v View) Sheet(presented Binding[bool], content Viewable) View {
	return v.presentation(presented, content, sheetPlan)
}

// Popover attaches a native SwiftUI popover to the view's bounds. SwiftUI
// writes false to presented when it dismisses the popover. Requires macOS 15.1.
func (v View) Popover(presented Binding[bool], content Viewable) View {
	return v.presentation(presented, content, popoverPlan)
}

// FullScreenCover presents content using a sheet, which is the standard
// full-screen presentation on macOS.
func (v View) FullScreenCover(presented Binding[bool], content Viewable) View {
	return v.Sheet(presented, content)
}

// ContextMenu attaches menuItems to the view's native context menu.
func (v View) ContextMenu(menuItems Viewable) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		var items View
		if menuItems != nil {
			items = menuItems.view()
		}
		content, err := items.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.ContextMenuMenuItems(base, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: content})
		if err != nil {
			return nil, fmt.Errorf("swiftui: context menu: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

func (v View) presentation(presented Binding[bool], content Viewable, plan swiftcall.Plan) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if plan.Symbol == popoverSymbol && !Available(FeaturePopover) {
			return nil, fmt.Errorf("swiftui: Popover: %w", ErrUnavailable)
		}
		base, err := erasedPresentationView(s, v)
		if err != nil {
			return nil, err
		}
		body, err := erasedPresentationView(s, content)
		if err != nil {
			return nil, err
		}
		binding, err := presented.swiftBinding(s)
		if err != nil {
			return nil, err
		}
		out, err := buildPresentation(s, base, binding.SwiftValue(), body, plan)
		if err != nil {
			return nil, fmt.Errorf("swiftui: presentation: %w", err)
		}
		s.Track(out)
		return swiftValue{out}, nil
	}}
}

// Alert presents title and message with an OK action.
func (v View) Alert(title, message string, presented Binding[bool]) View {
	return v.dialog(title, presented, Button("OK", nil), func(s *Scope, anchor, actions swiftuibind.View, title swiftValue, binding *swiftuibind.BindingBool) (swiftuibind.View, error) {
		msg, err := Text(message).materialize(s)
		if err != nil {
			return nil, err
		}
		return s.lib.AlertIsPresentedActionsMessageGenericParamBindingBoolClosureClosure(anchor, title, binding,
			swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: actions}, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: msg})
	})
}

// ConfirmationDialog presents actions while presented is true.
func (v View) ConfirmationDialog(title string, presented Binding[bool], actions Viewable) View {
	return v.dialog(title, presented, actions, func(s *Scope, anchor, actions swiftuibind.View, title swiftValue, binding *swiftuibind.BindingBool) (swiftuibind.View, error) {
		return s.lib.ConfirmationDialogIsPresentedTitleVisibilityActionsGenericParamBindingBoolVisibilityClosure(anchor, title, binding,
			swiftuibind.VisibilityAutomatic, swiftuibind.ValueBuilder[swiftuibind.View]{Fallback: actions})
	})
}

func (v View) dialog(title string, presented Binding[bool], actions Viewable, build func(*Scope, swiftuibind.View, swiftuibind.View, swiftValue, *swiftuibind.BindingBool) (swiftuibind.View, error)) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		var actionView View
		if actions != nil {
			actionView = actions.view()
		}
		buttons, err := actionView.materialize(s)
		if err != nil {
			return nil, err
		}
		label, err := boxSwiftString(s, title)
		if err != nil {
			return nil, err
		}
		binding, err := presented.swiftBinding(s)
		if err != nil {
			return nil, err
		}
		copy, err := binding.SwiftValue().Clone()
		if err != nil {
			return nil, err
		}
		boolBinding, err := s.lib.BindingBool().AdoptSwiftValue(copy)
		if err != nil {
			_ = copy.Close()
			return nil, err
		}
		s.Track(boolBinding)
		out, err := build(s, base, buttons, label, boolBinding)
		if err != nil {
			return nil, fmt.Errorf("swiftui: dialog: %w", err)
		}
		s.Track(out.SwiftValue())
		return out, nil
	}}
}

func erasedPresentationView(s *Scope, v Viewable) (*swiftuibind.AnyView, error) {
	var view View
	if v != nil {
		view = v.view()
	}
	built, err := view.materialize(s)
	if err != nil {
		return nil, err
	}
	out, err := s.lib.AnyView().New(built)
	if err == nil {
		s.Track(out)
	}
	return out, err
}

const sheetSymbol = "$s7SwiftUI4ViewPAAE5sheet11isPresented9onDismiss7contentQrAA7BindingVySbG_yycSgqd__yctAaBRd__lF"

// Swift's arm64 call right before the bl in the AnyView/Binding<Bool>
// probe pairs x0–x2 with Binding, x3–x4 with absent onDismiss, x5–x6
// with the borrowed thick result builder, and puts the receiver in x20.
// The content type and both witnesses follow the receiver type on the stack.
var sheetPlan = swiftcall.Plan{
	Symbol: sheetSymbol,
	Self:   swiftcall.SelfPointer,
	Args: []swiftcall.ArgSpec{
		{Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 3, Ownership: swiftcall.OwnershipBorrow},
		{Width: 8, Align: 8, Reg: 3, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow},
		{Width: 8, Align: 8, Reg: 5, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow},
	},
	Hidden: []swiftcall.ArgSpec{
		{Width: 8, Align: 8, Reg: 7, Stack: -1},
		{Width: 8, Align: 8, Reg: -1, Stack: 0},
		{Width: 8, Align: 8, Reg: -1, Stack: 1},
		{Width: 8, Align: 8, Reg: -1, Stack: 2},
	},
	IndirectResult: true,
}

func buildPresentation(s *Scope, base *swiftuibind.AnyView, binding *swiftgo.Value, body *swiftuibind.AnyView, plan swiftcall.Plan) (*swiftgo.Value, error) {
	lib := s.lib.SwiftLibrary()
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	desc, err := lib.Resolve(plan.Symbol + "QOMQ")
	if err != nil {
		return nil, err
	}
	typ, err := base.SwiftType()
	if err != nil {
		return nil, err
	}
	view, err := s.lib.Protocol("$s7SwiftUI4ViewMp")
	if err != nil {
		return nil, err
	}
	witness, err := typ.WitnessTable(view)
	if err != nil {
		return nil, err
	}
	hidden := []uintptr{typ.Pointer(), typ.Pointer(), witness, witness}
	retType, err := rt.OpaqueType(desc, hidden, 0)
	if err != nil {
		return nil, err
	}
	call, err := lib.Bind(plan)
	if err != nil {
		return nil, err
	}
	// The escaping callback owns a standalone copy of the content.
	// The active library does not use automatic Value cleanup, and
	// its scope may close while SwiftUI is still keeping the callback.
	snapshot, err := swiftruntime.NewManagedValue(typ)
	if err != nil {
		return nil, err
	}
	transferred := false
	defer func() {
		if !transferred {
			_ = snapshot.Destroy()
		}
	}()
	if err := body.SwiftValue().Borrow(snapshot.InitializeCopy); err != nil {
		return nil, err
	}
	keeper := &presentationContent{snapshot}
	build := func(dst unsafe.Pointer) error {
		err := typ.Copy(dst, keeper.value.Pointer())
		runtime.KeepAlive(keeper)
		return err
	}
	closure, err := swiftclosure.LendEscapingValueResultFunc(typ, build, build)
	if err != nil {
		return nil, err
	}
	defer closure.Close()
	layout := binding.Type().Layout()
	if layout.Size < 17 || layout.Size > 24 || layout.Stride != 24 {
		return nil, fmt.Errorf("unexpected three-word Binding<Bool> layout: %+v", layout)
	}
	var boolArg swiftcall.Arg
	if err := binding.Borrow(func(p unsafe.Pointer) error {
		words := *(*[2]uintptr)(p)
		// The last LLVM word is i1, not the trailing padding of the value.
		boolArg = swiftcall.Arg{Lo: words[0], Hi: words[1], W3: uintptr(*(*byte)(unsafe.Add(p, 16)) & 1)}
		return nil
	}); err != nil {
		return nil, err
	}
	bodyArg := swiftcall.Arg{Lo: closure.Function(), Hi: closure.Context()}
	out, err := lib.NewValue(retType, func(dst unsafe.Pointer) error {
		if plan.Symbol == popoverSymbol {
			anchor, err := popoverBounds(s, rt)
			if err != nil {
				return err
			}
			defer anchor.Close()
			return anchor.Borrow(func(p unsafe.Pointer) error {
				// Optional<Edge.Set>.none and isDetachable: false
				// are emitted as i16 256 and i1 false by Swift.
				_, err := call.ExecuteOn(base.SwiftValue(), uintptr(dst),
					[]swiftcall.Arg{boolArg, swiftcall.Int(uintptr(p)), swiftcall.Int(256), swiftcall.Int(0), bodyArg}, hidden...)
				return err
			})
		}
		_, err := call.ExecuteOn(base.SwiftValue(), uintptr(dst), []swiftcall.Arg{boolArg, {}, bodyArg}, hidden...)
		return err
	})
	if err == nil {
		runtime.AddCleanup(keeper, func(v *swiftruntime.ManagedValue) {
			_ = v.Destroy()
		}, snapshot)
		transferred = true
		closure.Detach()
	}
	return out, err
}

type presentationContent struct {
	value *swiftruntime.ManagedValue
}

const popoverSymbol = "$s7SwiftUI4ViewPAAE11popoverCore11isPresented16attachmentAnchor10arrowEdges0F10Detachable7contentQrAA7BindingVySbG_AA017PopoverAttachmentI0OAA4EdgeO3SetVSgSbqd__yctAaBRd__lF"

// The SDK wrapper inlines the default anchor and calls popoverCore. Its
// binding and content closure are borrowed, as in the native sheet. All
// four generic slots spill to the stack.
var popoverPlan = swiftcall.Plan{
	Symbol: popoverSymbol,
	Self:   swiftcall.SelfPointer,
	Args: []swiftcall.ArgSpec{
		{Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 3, Ownership: swiftcall.OwnershipBorrow},
		{Width: 8, Align: 8, Reg: 3, Stack: -1, Ownership: swiftcall.OwnershipBorrow},
		{Width: 2, Align: 2, Reg: 4, Stack: -1, Ownership: swiftcall.OwnershipBorrow},
		{Width: 1, Align: 1, Reg: 5, Stack: -1, Ownership: swiftcall.OwnershipBorrow},
		{Width: 8, Align: 8, Reg: 6, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow},
	},
	Hidden: []swiftcall.ArgSpec{
		{Width: 8, Align: 8, Reg: -1, Stack: 0},
		{Width: 8, Align: 8, Reg: -1, Stack: 1},
		{Width: 8, Align: 8, Reg: -1, Stack: 2},
		{Width: 8, Align: 8, Reg: -1, Stack: 3},
	},
	IndirectResult: true,
}

func popoverBounds(s *Scope, rt *swiftruntime.Runtime) (*swiftgo.Value, error) {
	lib := s.lib.SwiftLibrary()
	typ, err := s.lib.PopoverAttachmentAnchor().SwiftType()
	if err != nil {
		return nil, err
	}
	if typ.Layout().Size < 8 {
		return nil, fmt.Errorf("unexpected popover attachment anchor layout")
	}
	bounds, err := lib.Bind(swiftcall.Plan{
		Symbol: "$s7SwiftUI6AnchorV6SourceVAASo6CGRectVRszlE6boundsAEyAG_GvgZ",
		Result: swiftcall.ResultSpec{Kind: swiftcall.ResultInt, Ownership: swiftcall.OwnershipTake},
	})
	if err != nil {
		return nil, err
	}
	tagAddr, err := lib.Resolve("$s7SwiftUI23PopoverAttachmentAnchorO4rectyAcA0E0V6SourceVySo6CGRectV_GcACmFWC")
	if err != nil {
		return nil, err
	}
	rect := *(*uint32)(unsafe.Add(nil, tagAddr))
	return lib.NewValue(typ, func(p unsafe.Pointer) error {
		res, err := bounds.Execute(0, 0, nil)
		if err != nil {
			return err
		}
		*(*uintptr)(p) = res.R1
		if err := typ.InjectEnumTag(p, rect); err != nil {
			rt.Release(res.R1)
			return err
		}
		return nil
	})
}
