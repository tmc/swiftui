//go:build darwin && arm64

package pure

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/pure/internal/chartsbind"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// Chart3DScaleType configures the native scale. Its zero value is automatic.
type Chart3DScaleType struct {
	getter    string
	parameter float64
}

var (
	Chart3DScaleAutomatic  Chart3DScaleType
	Chart3DScaleLinear     = Chart3DScaleType{getter: "6linearACvgZ"}
	Chart3DScaleLog        = Chart3DScaleType{getter: "3logACvgZ"}
	Chart3DScaleSquareRoot = Chart3DScaleType{getter: "10squareRootACvgZ"}
)

// Chart3DScalePower constructs a power scale.
func Chart3DScalePower(exponent float64) Chart3DScaleType {
	return Chart3DScaleType{getter: "5power8exponentACSd_tFZ", parameter: exponent}
}

// Chart3DScaleSymmetricLog constructs a symmetric logarithmic scale.
func Chart3DScaleSymmetricLog(slopeAtZero float64) Chart3DScaleType {
	return Chart3DScaleType{getter: "12symmetricLog11slopeAtZeroACSd_tFZ", parameter: slopeAtZero}
}

// Chart3DNumericDomain is a closed domain for a Double coordinate axis.
type Chart3DNumericDomain struct{ Lower, Upper float64 }

// ChartXScale applies a scale to the x axis. A nil domain leaves it implicit.
func (v View) ChartXScale(domain *Chart3DNumericDomain, scale Chart3DScaleType) View {
	return v.chart3DScale("X", numericChart3DDomain(domain), scale)
}

// ChartYScale applies a scale to the y axis. A nil domain leaves it implicit.
func (v View) ChartYScale(domain *Chart3DNumericDomain, scale Chart3DScaleType) View {
	return v.chart3DScale("Y", numericChart3DDomain(domain), scale)
}

// ChartZScale applies a scale to the z axis when a domain is supplied.
func (v View) ChartZScale(domain *Chart3DNumericDomain, scale Chart3DScaleType) View {
	if domain == nil {
		return v
	}
	return v.chart3DScale("Z", numericChart3DDomain(domain), scale)
}

type chart3DDomain func(*swiftgo.Library) (*swiftgo.Value, uintptr, error)

func numericChart3DDomain(domain *Chart3DNumericDomain) chart3DDomain {
	if domain == nil {
		return nil
	}
	return (*domain).materialize
}

func (v View) chart3DScale(axis string, domain chart3DDomain, scale Chart3DScaleType) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
		charts := chartsbind.Default()
		if err := charts.Err(); err != nil {
			return nil, err
		}
		lib := charts.SwiftLibrary()
		option, err := scale.materialize(lib)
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
	}}
}

func chartScaleArg(register int, ownership swiftcall.Ownership) swiftcall.ArgSpec {
	return swiftcall.ArgSpec{Reg: register, Stack: -1, Width: 8, Align: 8, Ownership: ownership}
}

func (scale Chart3DScaleType) materialize(lib *swiftgo.Library) (*swiftruntime.ManagedValue, error) {
	const typeSymbol = "$s6Charts9ScaleTypeV"
	typ, err := lib.TypeByAccessor(typeSymbol + "Ma")
	if err != nil {
		return nil, err
	}
	if scale.getter == "" {
		return lib.WrapOptionalValue(typ, nil)
	}
	plan := swiftcall.Plan{Symbol: typeSymbol + scale.getter, IndirectResult: true}
	var args []swiftcall.Arg
	switch scale.getter {
	case "5power8exponentACSd_tFZ", "12symmetricLog11slopeAtZeroACSd_tFZ":
		plan.Args = []swiftcall.ArgSpec{{Kind: swiftcall.KindFloat, Reg: 0, Stack: -1, Width: 8, Align: 8}}
		args = []swiftcall.Arg{swiftcall.Float64(scale.parameter)}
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

func (d Chart3DNumericDomain) materialize(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
	if math.IsNaN(d.Lower) || math.IsNaN(d.Upper) || math.IsInf(d.Lower, 0) || math.IsInf(d.Upper, 0) || d.Lower > d.Upper {
		return nil, 0, fmt.Errorf("ui: invalid chart domain [%g, %g]", d.Lower, d.Upper)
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
		return nil, 0, fmt.Errorf("ui: unexpected %s layout: %+v", typ.Name(), layout)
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
