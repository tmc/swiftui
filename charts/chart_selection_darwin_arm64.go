//go:build darwin && arm64

package charts

import (
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartOptionalNumber is an optional Double used by Charts selection.
// Its zero value represents no selection.
type ChartOptionalNumber struct {
	Value float64
	Valid bool
}

// ChartXSelection binds the selected x coordinate through the native Charts
// modifier. Swift writes the current Double or no selection into binding.
func XSelection(binding swiftui.Binding[ChartOptionalNumber]) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
			charts := chartsbind.Default()
			if err := charts.Err(); err != nil {
				return nil, err
			}
			lib := charts.SwiftLibrary()
			base, err := erasedChartView(s, lib, v)
			if err != nil {
				return nil, err
			}
			defer base.Close()
			selection, err := chartNumberBinding(s, binding)
			if err != nil {
				return nil, err
			}
			defer selection.Close()
			double, err := lib.TypeByMangledName("Sd")
			if err != nil {
				return nil, err
			}
			protocol, err := charts.Protocol("$s6Charts9PlottableMp")
			if err != nil {
				return nil, err
			}
			witness, err := double.WitnessTable(protocol)
			if err != nil {
				return nil, err
			}
			return callChartViewModifier(s, lib, base, chartXSelectionPlan, []uintptr{double.Pointer(), witness}, func(invoke func([]swiftcall.Arg) error) error {
				return selection.SwiftValue().Borrow(func(p unsafe.Pointer) error {
					return invoke([]swiftcall.Arg{swiftcall.Int(uintptr(p))})
				})
			})
		})
	}
}

func chartNumberBinding(s *viewcore.Scope, b swiftui.Binding[ChartOptionalNumber]) (*swiftuibind.Binding[swiftuibind.SwiftValue], error) {
	lib := s.SwiftLibrary()
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	double, err := lib.TypeByMangledName("Sd")
	if err != nil {
		return nil, err
	}
	opt, err := rt.OptionalType(double)
	if err != nil {
		return nil, err
	}
	if layout := double.Layout(); layout.Size != 8 || layout.Alignment != 8 || !layout.Trivial {
		return nil, fmt.Errorf("swiftui: unexpected Double layout: %+v", layout)
	}
	build := func() (*swiftgo.Value, error) {
		value := b.Get()
		return lib.NewValue(opt, func(p unsafe.Pointer) error {
			return writeChartNumber(double, p, value)
		})
	}
	seed, err := build()
	if err != nil {
		return nil, err
	}
	defer seed.Close()
	return s.Lib().Binding().NewGetSet(swiftuibind.EscapingValueBuilder[swiftuibind.SwiftValue]{
		Fallback: viewcore.SwiftValue{Value: seed},
		BuildOwned: func() (swiftuibind.SwiftValue, error) {
			value, err := build()
			return viewcore.SwiftValue{Value: value}, err
		},
	}, func(p unsafe.Pointer) error {
		value, err := readChartNumber(double, p)
		if err != nil {
			return err
		}
		b.Set(value)
		return nil
	})
}

func writeChartNumber(double swiftruntime.Type, p unsafe.Pointer, v ChartOptionalNumber) error {
	if !v.Valid {
		return double.StoreSinglePayloadTag(p, 1, 1)
	}
	*(*float64)(p) = v.Value
	return double.StoreSinglePayloadTag(p, 0, 1)
}

func readChartNumber(double swiftruntime.Type, p unsafe.Pointer) (ChartOptionalNumber, error) {
	tag, err := double.SinglePayloadTag(p, 1)
	if err != nil || tag != 0 {
		return ChartOptionalNumber{}, err
	}
	return ChartOptionalNumber{Value: *(*float64)(p), Valid: true}, nil
}

// The compiler passes the Binding<Double?> indirectly. The generic arguments
// are Self and Double, followed by the swiftui.View and Plottable witnesses.
var chartXSelectionPlan = swiftcall.Plan{
	Symbol: "$s7SwiftUI4ViewP6ChartsE15chartXSelection5valueQrAA7BindingVyqd__SgG_tAD9PlottableRd__lF",
	Self:   swiftcall.SelfPointer, IndirectResult: true,
	Args: []swiftcall.ArgSpec{chartScaleArg(0, swiftcall.OwnershipBorrow)},
	Hidden: []swiftcall.ArgSpec{
		chartScaleArg(1, swiftcall.OwnershipNone),
		chartScaleArg(2, swiftcall.OwnershipNone),
		chartScaleArg(3, swiftcall.OwnershipNone),
		chartScaleArg(4, swiftcall.OwnershipNone),
	},
}
