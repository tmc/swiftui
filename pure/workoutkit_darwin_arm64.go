//go:build darwin && arm64

package pure

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

const (
	workoutKitImage      = "/System/Library/Frameworks/WorkoutKit.framework/WorkoutKit"
	workoutOverlayImage  = "/System/Library/Frameworks/_WorkoutKit_SwiftUI.framework/_WorkoutKit_SwiftUI"
	foundationImage      = "/System/Library/Frameworks/Foundation.framework/Foundation"
	workoutPreviewSymbol = "$s7SwiftUI4ViewP012_WorkoutKit_aB0E14workoutPreview_11isPresentedQr0dE00D4PlanV_AA7BindingVySbGtF"
)

// WorkoutPlan is an owned WorkoutKit plan. Obtain it with [DecodeWorkoutPlan]
// and close it after all views using the plan have finished rendering.
type WorkoutPlan struct {
	value *swiftgo.Value
	lib   *swiftgo.Library
}

// Close releases the plan. It is safe to call on a nil or closed plan.
func (p *WorkoutPlan) Close() error {
	if p == nil {
		return nil
	}
	defer p.lib.Close()
	return p.value.Close()
}

var workoutDataInit = swiftcall.Plan{
	Symbol: "$s10Foundation4DataV5bytes5countACSV_SitcfC",
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Reg: 0, Stack: -1, Width: 8, Align: 8},
		{Kind: swiftcall.KindInt, Reg: 1, Stack: -1, Width: 8, Align: 8},
	},
}

// SIL declares Data owned. The native initializer consumes the two registers
// returned by Foundation.Data.init(bytes:count:), including on Swift throws.
var workoutPlanInit = swiftcall.Plan{
	Symbol: "$s10WorkoutKit0A4PlanV4fromAC10Foundation4DataV_tKcfC",
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Reg: 0, Stack: -1, Width: 8, Align: 8, Count: 2},
	},
	IndirectResult: true,
	Throws:         true,
}

// DecodeWorkoutPlan reads bytes produced by WorkoutKit.WorkoutPlan's
// dataRepresentation. WorkoutKit is available on macOS 15 and later.
func DecodeWorkoutPlan(data []byte) (*WorkoutPlan, error) {
	lib, err := swiftgo.Open(workoutKitImage, swiftgo.WithMinimumMacOS("15.0"))
	if err != nil {
		return nil, err
	}
	v, err := decodeWorkoutPlan(lib, data)
	if err != nil {
		_ = lib.Close()
		return nil, fmt.Errorf("ui: decode workout plan: %w", err)
	}
	return &WorkoutPlan{value: v, lib: lib}, nil
}

func decodeWorkoutPlan(lib *swiftgo.Library, data []byte) (*swiftgo.Value, error) {
	makePlan, err := lib.Bind(workoutPlanInit)
	if err != nil {
		return nil, err
	}
	typ, err := lib.TypeByAccessor("$s10WorkoutKit0A4PlanVMa")
	if err != nil {
		return nil, err
	}
	foundation, err := swiftgo.Open(foundationImage)
	if err != nil {
		return nil, err
	}
	defer foundation.Close()
	makeData, err := foundation.Bind(workoutDataInit)
	if err != nil {
		return nil, err
	}
	return lib.NewValue(typ, func(dst unsafe.Pointer) error {
		var empty byte
		src := &empty
		if len(data) > 0 {
			src = &data[0]
		}
		var pin runtime.Pinner
		pin.Pin(src)
		defer pin.Unpin()
		res, err := makeData.Execute(0, 0, []swiftcall.Arg{
			swiftcall.Int(uintptr(unsafe.Pointer(src))),
			swiftcall.Int(uintptr(len(data))),
		})
		if err != nil {
			return err
		}
		_, err = makePlan.Execute(0, uintptr(dst), []swiftcall.Arg{{Lo: res.R1, Hi: res.R2}})
		return err
	})
}

// arm64 lowering for the WorkoutKit overlay's generic View extension.
// SIL marks WorkoutPlan, Binding<Bool>, and Self as borrowed. LLVM passes
// the frozen Binding<Bool> fields as an i64, a pointer, and an i1.
var workoutPreviewPlan = swiftcall.Plan{
	Symbol: workoutPreviewSymbol,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Reg: 0, Stack: -1, Width: 8, Align: 8},
		{Kind: swiftcall.KindInt, Reg: 1, Stack: -1, Width: 8, Align: 8},
		{Kind: swiftcall.KindInt, Reg: 2, Stack: -1, Width: 8, Align: 8},
		{Kind: swiftcall.KindInt, Reg: 3, Stack: -1, Width: 1, Align: 1},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Reg: 4, Stack: -1, Width: 8, Align: 8},
		{Kind: swiftcall.KindInt, Reg: 5, Stack: -1, Width: 8, Align: 8},
	},
	Self:           swiftcall.SelfPointer,
	IndirectResult: true,
}

// WorkoutPreview returns WorkoutKit's native preview view for plan. A nil
// plan produces an empty view. The presentation binding is constant true,
// matching the legacy overlay. The system chooses what renders on macOS.
func WorkoutPreview(plan *WorkoutPlan) View {
	if plan == nil {
		return Empty()
	}
	return View{build: func(s *Scope) (swiftui.View, error) {
		v, err := materializeWorkoutPreview(s, plan.value)
		if err != nil {
			return nil, fmt.Errorf("ui: workout preview: %w", err)
		}
		s.Track(v)
		return swiftValue{v}, nil
	}}
}

func materializeWorkoutPreview(s *Scope, plan *swiftgo.Value) (*swiftgo.Value, error) {
	if !plan.Type().Valid() {
		return nil, swiftgo.ErrClosed
	}
	overlay, err := swiftgo.Open(workoutOverlayImage, swiftgo.WithMinimumMacOS("15.0"))
	if err != nil {
		return nil, err
	}
	defer overlay.Close()
	call, err := overlay.Bind(workoutPreviewPlan)
	if err != nil {
		return nil, err
	}
	descriptor, err := overlay.Resolve(workoutPreviewSymbol + "QOMQ")
	if err != nil {
		return nil, err
	}
	color := s.lib.Color().Clear()
	if color == nil {
		return nil, s.valueError()
	}
	defer color.Close()
	proto, err := s.lib.Protocol("$s7SwiftUI4ViewMp")
	if err != nil {
		return nil, err
	}
	colorType, err := color.SwiftType()
	if err != nil {
		return nil, err
	}
	witness, err := colorType.WitnessTable(proto)
	if err != nil {
		return nil, err
	}
	lib := s.lib.SwiftLibrary()
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	context := []uintptr{colorType.Pointer(), witness}
	result, err := rt.OpaqueType(descriptor, context, 0)
	if err != nil {
		return nil, err
	}
	binding, err := ConstantBinding(true).SwiftConstant(s)
	if err != nil {
		return nil, err
	}
	return lib.NewValue(result, func(dst unsafe.Pointer) error {
		return callWorkoutPreview(call, dst, plan, binding.SwiftValue(), color.SwiftValue(), context)
	})
}

func callWorkoutPreview(call *swiftgo.BoundPlan, dst unsafe.Pointer, plan, binding, color *swiftgo.Value, context []uintptr) error {
	layout := binding.Type().Layout()
	if layout.Size != 17 || layout.Alignment != 8 {
		return fmt.Errorf("unexpected Binding<Bool> layout: %+v", layout)
	}
	return plan.Borrow(func(workout unsafe.Pointer) error {
		return binding.Borrow(func(visible unsafe.Pointer) error {
			words := (*[2]uintptr)(visible)
			args := []swiftcall.Arg{
				swiftcall.Int(uintptr(workout)),
				swiftcall.Int(words[0]),
				swiftcall.Int(words[1]),
				swiftcall.Int(uintptr(*(*byte)(unsafe.Add(visible, 16))) & 1),
			}
			return color.Borrow(func(self unsafe.Pointer) error {
				_, err := call.Execute(uintptr(self), uintptr(dst), args, context...)
				return err
			})
		})
	})
}
