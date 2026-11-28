//go:build darwin && arm64

package charts

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

func finiteChartCoordinate(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func chartScaleArg(register int, ownership swiftcall.Ownership) swiftcall.ArgSpec {
	return swiftcall.ArgSpec{Reg: register, Stack: -1, Width: 8, Align: 8, Ownership: ownership}
}

func chartCameraPresetValue(lib *swiftgo.Library, typeSymbol, getter string) (*swiftgo.Value, error) {
	typ, err := lib.TypeByAccessor(typeSymbol + "Ma")
	if err != nil {
		return nil, err
	}
	call, err := lib.Bind(swiftcall.Plan{Symbol: typeSymbol + getter, IndirectResult: true})
	if err != nil {
		return nil, err
	}
	return lib.NewValue(typ, func(dst unsafe.Pointer) error {
		_, err := call.Execute(0, uintptr(dst), nil)
		return err
	})
}

func erasedChartView(s *viewcore.Scope, lib *swiftgo.Library, v swiftui.Viewable) (*swiftgo.Value, error) {
	root, err := viewcore.MaterializeView(s, v)
	if err != nil {
		return nil, err
	}
	erased, err := s.Lib().AnyView().New(root)
	if err != nil {
		return nil, err
	}
	defer erased.Close()
	return viewcore.CopySwiftValue(lib, erased.SwiftValue())
}

func callChartViewModifier(s *viewcore.Scope, lib *swiftgo.Library, base *swiftgo.Value, plan swiftcall.Plan, domain []uintptr, args func(func([]swiftcall.Arg) error) error) (swiftuibind.View, error) {
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	vp, err := s.Lib().Protocol("$s7SwiftUI4ViewMp")
	if err != nil {
		return nil, err
	}
	bt := base.Type()
	witness, err := bt.WitnessTable(vp)
	if err != nil {
		return nil, err
	}
	hidden := []uintptr{bt.Pointer(), witness}
	if len(domain) != 0 {
		hidden = []uintptr{bt.Pointer(), domain[0], witness, domain[1]}
	}
	desc, err := lib.Resolve(plan.Symbol + "QOMQ")
	if err != nil {
		return nil, err
	}
	outType, err := rt.OpaqueType(desc, hidden, 0)
	if err != nil {
		return nil, err
	}
	call, err := lib.Bind(plan)
	if err != nil {
		return nil, err
	}
	out, err := lib.NewValue(outType, func(dst unsafe.Pointer) error {
		return args(func(values []swiftcall.Arg) error {
			_, err := call.ExecuteOn(base, uintptr(dst), values, hidden...)
			return err
		})
	})
	if err != nil {
		return nil, fmt.Errorf("charts: view modifier: %w", err)
	}
	defer out.Close()
	value, err := viewcore.CopySwiftValue(s.SwiftLibrary(), out)
	if err != nil {
		return nil, err
	}
	s.Track(value)
	return viewcore.SwiftValue{Value: value}, nil
}
