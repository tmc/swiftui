//go:build darwin && arm64

package charts3d

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// XScale returns a modifier that applies a scale to the x axis. A nil domain leaves it implicit.
func XScale(domain *NumericDomain, scale ScaleType) swiftui.Modifier {
	return charts.XScale(domain, scale)
}

// YScale returns a modifier that applies a scale to the y axis. A nil domain leaves it implicit.
func YScale(domain *NumericDomain, scale ScaleType) swiftui.Modifier {
	return charts.YScale(domain, scale)
}

// ZScale returns a modifier that applies a scale to the z axis when a domain is supplied.
func ZScale(domain *NumericDomain, scale ScaleType) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		if domain == nil {
			return v
		}
		d := *domain
		return applyChart3DScale(v, "Z", func(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
			return materializeNumericDomain(lib, d)
		}, scale)
	}
}

type chart3DDomain func(*swiftgo.Library) (*swiftgo.Value, uintptr, error)

func applyChart3DScale(v swiftui.View, axis string, domain chart3DDomain, scale ScaleType) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if err := requireChart3D("scale"); err != nil {
			return nil, err
		}
		c := chartsbind.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		lib := c.SwiftLibrary()
		option, err := materializeScaleType(lib, scale)
		if err != nil {
			return nil, err
		}
		defer option.Destroy()
		base, err := erasedChartView(s, lib, v)
		if err != nil {
			return nil, err
		}
		defer base.Close()
		plan := swiftcall.Plan{
			Symbol: "$s7SwiftUI4ViewP6ChartsE11chart" + axis + "Scale",
			Self:   swiftcall.SelfPointer, IndirectResult: true,
		}
		optionArg := swiftcall.Int(uintptr(option.Pointer()))
		if domain == nil {
			plan.Symbol += "4typeQrAD9ScaleTypeVSg_tF"
			plan.Args = []swiftcall.ArgSpec{chartScaleArg(0, swiftcall.OwnershipBorrow)}
			plan.Hidden = []swiftcall.ArgSpec{chartScaleArg(1, swiftcall.OwnershipNone), chartScaleArg(2, swiftcall.OwnershipNone)}
			return callChartViewModifier(s, lib, base, plan, nil, func(invoke func([]swiftcall.Arg) error) error {
				return invoke([]swiftcall.Arg{optionArg})
			})
		}
		rangeValue, witness, err := domain(lib)
		if err != nil {
			return nil, err
		}
		defer rangeValue.Close()
		// IR passes the range and optional indirectly, then Self, Domain,
		// and their witnesses in that order. Receiver storage is in x20.
		plan.Symbol += "6domain4typeQrqd___AD9ScaleTypeVSgtAD0I6DomainRd__lF"
		plan.Args = []swiftcall.ArgSpec{chartScaleArg(0, swiftcall.OwnershipBorrow), chartScaleArg(1, swiftcall.OwnershipBorrow)}
		plan.Hidden = []swiftcall.ArgSpec{chartScaleArg(2, swiftcall.OwnershipNone), chartScaleArg(3, swiftcall.OwnershipNone), chartScaleArg(4, swiftcall.OwnershipNone), chartScaleArg(5, swiftcall.OwnershipNone)}
		return callChartViewModifier(s, lib, base, plan, []uintptr{rangeValue.Type().Pointer(), witness}, func(invoke func([]swiftcall.Arg) error) error {
			return rangeValue.Borrow(func(p unsafe.Pointer) error {
				return invoke([]swiftcall.Arg{swiftcall.Int(uintptr(p)), optionArg})
			})
		})
	})
}

func chartScaleArg(register int, ownership swiftcall.Ownership) swiftcall.ArgSpec {
	return swiftcall.ArgSpec{Reg: register, Stack: -1, Width: 8, Align: 8, Ownership: ownership}
}

func scaleTypeGetter(scale ScaleType) string {
	switch scale.Kind {
	case charts.ScaleKindLinear:
		return "6linearACvgZ"
	case charts.ScaleKindLog:
		return "3logACvgZ"
	case charts.ScaleKindSquareRoot:
		return "10squareRootACvgZ"
	case charts.ScaleKindDate:
		return "4dateACvgZ"
	case charts.ScaleKindPower:
		return "5power8exponentACSd_tFZ"
	case charts.ScaleKindSymmetricLog:
		return "12symmetricLog11slopeAtZeroACSd_tFZ"
	default:
		return ""
	}
}

func materializeScaleType(lib *swiftgo.Library, scale ScaleType) (*swiftruntime.ManagedValue, error) {
	const typeSymbol = "$s6Charts9ScaleTypeV"
	typ, err := lib.TypeByAccessor(typeSymbol + "Ma")
	if err != nil {
		return nil, err
	}
	getter := scaleTypeGetter(scale)
	if getter == "" {
		return lib.WrapOptionalValue(typ, nil)
	}
	plan := swiftcall.Plan{Symbol: typeSymbol + getter, IndirectResult: true}
	var args []swiftcall.Arg
	switch scale.Kind {
	case charts.ScaleKindPower, charts.ScaleKindSymmetricLog:
		plan.Args = []swiftcall.ArgSpec{{Kind: swiftcall.KindFloat, Reg: 0, Stack: -1, Width: 8, Align: 8}}
		args = []swiftcall.Arg{swiftcall.Float64(scale.Parameter)}
	}
	call, err := lib.Bind(plan)
	if err != nil {
		return nil, err
	}
	value, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		_, err := call.Execute(0, uintptr(dst), args)
		return err
	})
	if err != nil {
		return nil, err
	}
	defer value.Close()
	return lib.WrapOptionalValue(typ, value)
}

func materializeNumericDomain(lib *swiftgo.Library, d NumericDomain) (*swiftgo.Value, uintptr, error) {
	if math.IsNaN(d.Lower) || math.IsNaN(d.Upper) || math.IsInf(d.Lower, 0) || math.IsInf(d.Upper, 0) || d.Lower > d.Upper {
		return nil, 0, fmt.Errorf("charts3d: invalid chart domain [%g, %g]", d.Lower, d.Upper)
	}
	return materializeChart3DScaleDomain(lib, "SNySdG", d.Lower, d.Upper)
}

// Both Swift ClosedRange constructors return the endpoints in declaration
// order. Check the live field offsets before initializing the Swift buffer.
func materializeChart3DScaleDomain[T int | float64](lib *swiftgo.Library, name string, lower, upper T) (*swiftgo.Value, uintptr, error) {
	typ, err := lib.TypeByMangledName(name)
	if err != nil {
		return nil, 0, err
	}
	fields, err := typ.FieldOffsets()
	if err != nil {
		return nil, 0, err
	}
	layout := typ.Layout()
	if layout.Size != 16 || layout.Alignment != 8 || !layout.Trivial || len(fields) != 2 || fields[0] != 0 || fields[1] != 8 {
		return nil, 0, fmt.Errorf("charts3d: unexpected %s layout: %+v", typ.Name(), layout)
	}
	proto, err := chartsbind.Default().Protocol("$s6Charts11ScaleDomainMp")
	if err != nil {
		return nil, 0, err
	}
	witness, err := typ.WitnessTable(proto)
	if err != nil {
		return nil, 0, err
	}
	value, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		*(*[2]T)(dst) = [2]T{lower, upper}
		return nil
	})
	return value, witness, err
}
