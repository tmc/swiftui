//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"

	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ProgressViewValue shows determinate SwiftUI progress. Value must be finite,
// and total must be finite and positive.
func ProgressViewValue(value, total float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		if math.IsNaN(value) || math.IsInf(value, 0) || !(total > 0) || math.IsInf(total, 0) {
			return nil, fmt.Errorf("swiftui: ProgressViewValue requires a finite value and positive finite total")
		}
		result, err := buildProgressView(s, value, total)
		if err != nil {
			return nil, fmt.Errorf("swiftui: ProgressViewValue: %w", err)
		}
		return result, nil
	}}
}

// SwiftGen extracts the arm64 plan for ProgressView<EmptyView, EmptyView>.init(value:total:)
// specialized with Double to an indirect result, two owned indirect inputs,
// and the Double metadata and BinaryFloatingPoint witness in x2 and x3.
var progressViewPlan = swiftcall.Plan{
	Symbol:         "$s7SwiftUI12ProgressViewV5value5totalACyAA05EmptyD0VAGGqd__Sg_qd__tcAGRszAGRs_SBRd__lufC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Count: 1, Reg: 0, Stack: -1, Ownership: swiftcall.OwnershipTake},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Count: 1, Reg: 1, Stack: -1, Ownership: swiftcall.OwnershipTake},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Count: 1, Reg: 2, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Count: 1, Reg: 3, Stack: -1},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

func buildProgressView(s *Scope, value, total float64) (swiftuibind.View, error) {
	lib := s.lib.SwiftLibrary()
	plan, err := lib.Bind(progressViewPlan)
	if err != nil {
		return nil, err
	}
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	double, err := lib.TypeByMangledName("Sd")
	if err != nil {
		return nil, err
	}
	if layout := double.Layout(); layout.Size != 8 || layout.Alignment != 8 || !layout.Trivial {
		return nil, fmt.Errorf("unexpected Swift Double layout: %+v", layout)
	}
	protocol, err := s.lib.Protocol("$sSBMp")
	if err != nil {
		return nil, err
	}
	witness, err := double.WitnessTable(protocol)
	if err != nil {
		return nil, err
	}
	resultType, err := s.lib.ProgressViewEmptyViewEmptyView().SwiftType()
	if err != nil {
		return nil, err
	}
	number, err := swiftruntime.NewManagedValue(double)
	if err != nil {
		return nil, err
	}
	defer number.Destroy()
	*(*float64)(number.Pointer()) = value
	number.SetInitialized()
	optional, err := rt.NewOptionalSome(number)
	if err != nil {
		return nil, err
	}
	defer optional.Destroy()
	*(*float64)(number.Pointer()) = total
	result, err := lib.NewValue(resultType, func(dst unsafe.Pointer) error {
		args := []swiftcall.Arg{
			swiftcall.Int(uintptr(optional.Pointer())),
			swiftcall.Int(uintptr(number.Pointer())),
		}
		_, err := plan.Execute(0, uintptr(dst), args, double.Pointer(), witness)
		runtime.KeepAlive(optional)
		runtime.KeepAlive(number)
		if err == nil {
			optional.Discard()
			number.Discard()
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	s.Track(result)
	return swiftValue{result}, nil
}
