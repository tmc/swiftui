//go:build darwin && arm64

package charts

import (
	"fmt"
	"math"
	"time"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/foundationdatebind"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// ScaleKind identifies the native Swift Charts axis scale transform.
type ScaleKind uint8

const (
	ScaleKindAutomatic ScaleKind = iota
	ScaleKindLinear
	ScaleKindLog
	ScaleKindSquareRoot
	ScaleKindDate
	ScaleKindPower
	ScaleKindSymmetricLog
)

// ScaleType configures a native Swift Charts scale. Its zero value is automatic.
type ScaleType struct {
	Kind      ScaleKind
	Parameter float64
}

var (
	ScaleAutomatic  ScaleType
	ScaleLinear     = ScaleType{Kind: ScaleKindLinear}
	ScaleLog        = ScaleType{Kind: ScaleKindLog}
	ScaleSquareRoot = ScaleType{Kind: ScaleKindSquareRoot}
	ScaleDate       = ScaleType{Kind: ScaleKindDate}
)

// ScalePower constructs a power scale.
func ScalePower(exponent float64) ScaleType {
	return ScaleType{Kind: ScaleKindPower, Parameter: exponent}
}

// ScaleSymmetricLog constructs a symmetric logarithmic scale.
func ScaleSymmetricLog(slopeAtZero float64) ScaleType {
	return ScaleType{Kind: ScaleKindSymmetricLog, Parameter: slopeAtZero}
}

// NumericDomain is a closed domain for a Double coordinate axis.
type NumericDomain struct{ Lower, Upper float64 }

// IntegerDomain is a closed domain for a Swift Int scale.
type IntegerDomain struct{ Lower, Upper int }

// DateDomain is a closed domain of Foundation Date values at millisecond resolution.
type DateDomain struct{ Lower, Upper time.Time }

// TimeUnit is the calendar unit used to bin a native temporal point.
type TimeUnit uint8

const (
	TimeUnitDay TimeUnit = iota
	TimeUnitWeek
	TimeUnitMonth
	TimeUnitYear
	TimeUnitHour
	TimeUnitMinute
)

// XScale returns a modifier that applies a scale to the x axis. A nil domain leaves it implicit.
func XScale(domain *NumericDomain, scale ScaleType) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return applyChartScale(v, "X", numericChartDomain(domain), scale)
	}
}

// YScale returns a modifier that applies a scale to the y axis. A nil domain leaves it implicit.
func YScale(domain *NumericDomain, scale ScaleType) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return applyChartScale(v, "Y", numericChartDomain(domain), scale)
	}
}

// XIntegerScale returns a modifier that applies an integer domain and scale to the x axis.
func XIntegerScale(domain IntegerDomain, scale ScaleType) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return applyChartScale(v, "X", domain.materialize, scale)
	}
}

// YIntegerScale returns a modifier that applies an integer domain and scale to the y axis.
func YIntegerScale(domain IntegerDomain, scale ScaleType) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return applyChartScale(v, "Y", domain.materialize, scale)
	}
}

// XDateScale returns a modifier that applies a Date domain and scale to the x axis.
func XDateScale(domain DateDomain, scale ScaleType) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return applyChartScale(v, "X", domain.materialize, scale)
	}
}

// YDateScale returns a modifier that applies a Date domain and scale to the y axis.
func YDateScale(domain DateDomain, scale ScaleType) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return applyChartScale(v, "Y", domain.materialize, scale)
	}
}

type chartScaleDomainFunc func(*swiftgo.Library) (*swiftgo.Value, uintptr, error)

func numericChartDomain(domain *NumericDomain) chartScaleDomainFunc {
	if domain == nil {
		return nil
	}
	d := *domain
	return d.materialize
}

func applyChartScale(v swiftui.View, axis string, domain chartScaleDomainFunc, scale ScaleType) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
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
	})
}

func (scale ScaleType) getter() string {
	switch scale.Kind {
	case ScaleKindLinear:
		return "6linearACvgZ"
	case ScaleKindLog:
		return "3logACvgZ"
	case ScaleKindSquareRoot:
		return "10squareRootACvgZ"
	case ScaleKindDate:
		return "4dateACvgZ"
	case ScaleKindPower:
		return "5power8exponentACSd_tFZ"
	case ScaleKindSymmetricLog:
		return "12symmetricLog11slopeAtZeroACSd_tFZ"
	default:
		return ""
	}
}

func (scale ScaleType) materialize(lib *swiftgo.Library) (*swiftruntime.ManagedValue, error) {
	const typeSymbol = "$s6Charts9ScaleTypeV"
	typ, err := lib.TypeByAccessor(typeSymbol + "Ma")
	if err != nil {
		return nil, err
	}
	getter := scale.getter()
	if getter == "" {
		return lib.WrapOptionalValue(typ, nil)
	}
	plan := swiftcall.Plan{Symbol: typeSymbol + getter, IndirectResult: true}
	var args []swiftcall.Arg
	switch scale.Kind {
	case ScaleKindPower, ScaleKindSymmetricLog:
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

func (d NumericDomain) materialize(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
	if math.IsNaN(d.Lower) || math.IsNaN(d.Upper) || math.IsInf(d.Lower, 0) || math.IsInf(d.Upper, 0) || d.Lower > d.Upper {
		return nil, 0, fmt.Errorf("charts: invalid chart domain [%g, %g]", d.Lower, d.Upper)
	}
	return materializeChartScaleDomain(lib, "SNySdG", d.Lower, d.Upper)
}

func (d IntegerDomain) materialize(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
	if d.Lower > d.Upper {
		return nil, 0, fmt.Errorf("charts: invalid chart domain [%d, %d]", d.Lower, d.Upper)
	}
	return materializeChartScaleDomain(lib, "SNySiG", d.Lower, d.Upper)
}

// Both Swift ClosedRange constructors return the endpoints in declaration
// order. Check the live field offsets before initializing the Swift buffer.
func materializeChartScaleDomain[T int | float64](lib *swiftgo.Library, name string, lower, upper T) (*swiftgo.Value, uintptr, error) {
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
		return nil, 0, fmt.Errorf("charts: unexpected %s layout: %+v", typ.Name(), layout)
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

func chartDate(millis int64) (*foundationdatebind.Date, error) {
	lib := foundationdatebind.Default()
	date := lib.Date().NewTimeIntervalSince1970(float64(millis) / 1000)
	if date == nil {
		if err := lib.Err(); err != nil {
			return nil, err
		}
		return nil, swiftgo.ErrClosed
	}
	return date, nil
}

func (d DateDomain) materialize(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
	lowerMS, upperMS := d.Lower.UnixMilli(), d.Upper.UnixMilli()
	if lowerMS > upperMS {
		return nil, 0, fmt.Errorf("charts: chart date domain has reversed endpoints")
	}
	lower, err := chartDate(lowerMS)
	if err != nil {
		return nil, 0, err
	}
	defer lower.Close()
	upper, err := chartDate(upperMS)
	if err != nil {
		return nil, 0, err
	}
	defer upper.Close()

	typ, err := lib.TypeByMangledName("SNy10Foundation4DateVG")
	if err != nil {
		return nil, 0, err
	}
	elem, err := lib.TypeByMangledName("10Foundation4DateV")
	if err != nil {
		return nil, 0, err
	}
	fields, err := typ.FieldOffsets()
	if err != nil {
		return nil, 0, err
	}
	layout, dateLayout := typ.Layout(), elem.Layout()
	if len(fields) != 2 || fields[0] != 0 || fields[1] != dateLayout.Stride || layout.Size != fields[1]+dateLayout.Size ||
		lower.SwiftValue().Type().Pointer() != elem.Pointer() || upper.SwiftValue().Type().Pointer() != elem.Pointer() {
		return nil, 0, fmt.Errorf("charts: unexpected ClosedRange<Date> layout")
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
		if err := lower.SwiftValue().Borrow(func(src unsafe.Pointer) error { return elem.Copy(dst, src) }); err != nil {
			return err
		}
		err := upper.SwiftValue().Borrow(func(src unsafe.Pointer) error { return elem.Copy(unsafe.Add(dst, fields[1]), src) })
		if err != nil {
			_ = elem.Destroy(dst)
		}
		return err
	})
	return value, witness, err
}

func (unit TimeUnit) materialize(lib *swiftgo.Library) (*swiftruntime.ManagedValue, error) {
	const stem = "$s10Foundation8CalendarV9ComponentO"
	name := "3day"
	switch unit {
	case TimeUnitWeek:
		name = "10weekOfYear"
	case TimeUnitMonth:
		name = "5month"
	case TimeUnitYear:
		name = "4year"
	case TimeUnitHour:
		name = "4hour"
	case TimeUnitMinute:
		name = "6minute"
	}
	typ, err := lib.TypeByAccessor(stem + "Ma")
	if err != nil {
		return nil, err
	}
	tag, err := lib.EnumCaseTag(stem + name + "yA2EmFWC")
	if err != nil {
		return nil, err
	}
	return swiftruntime.NewEnumEmpty(typ, tag)
}

func chartDateCoordinate(s *viewcore.Scope, c *chartsbind.Library, label string, millis int64, unit TimeUnit) (*swiftgo.Value, error) {
	lib := c.SwiftLibrary()
	date, err := chartDate(millis)
	if err != nil {
		return nil, err
	}
	defer date.Close()
	u, err := unit.materialize(lib)
	if err != nil {
		return nil, err
	}
	defer u.Destroy()
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	calendarType, err := lib.TypeByMangledName("10Foundation8CalendarV")
	if err != nil {
		return nil, err
	}
	calendar, err := rt.NewOptionalNone(calendarType)
	if err != nil {
		return nil, err
	}
	defer calendar.Destroy()
	text, err := viewcore.BoxSwiftString(s, label)
	if err != nil {
		return nil, err
	}
	str, err := lib.TypeByMangledName("SS")
	if err != nil {
		return nil, err
	}
	sp, err := c.Protocol("$sSyMp")
	if err != nil {
		return nil, err
	}
	witness, err := str.WitnessTable(sp)
	if err != nil {
		return nil, err
	}
	dateType, err := lib.TypeByMangledName("10Foundation4DateV")
	if err != nil {
		return nil, err
	}
	outType, err := c.PlottableValue().SwiftType(dateType)
	if err != nil {
		return nil, err
	}
	call, err := lib.Bind(chartDateCoordinatePlan)
	if err != nil {
		return nil, err
	}
	out, err := lib.NewValue(outType, func(dst unsafe.Pointer) error {
		return text.Borrow(func(name unsafe.Pointer) error {
			return date.SwiftValue().Borrow(func(value unsafe.Pointer) error {
				args := []swiftcall.Arg{
					swiftcall.Int(uintptr(name)),
					swiftcall.Int(uintptr(value)),
					swiftcall.Int(uintptr(u.Pointer())),
					swiftcall.Int(uintptr(calendar.Pointer())),
				}
				_, err := call.Execute(0, uintptr(dst), args, str.Pointer(), witness)
				return err
			})
		})
	})
	if err != nil {
		return nil, err
	}
	s.Track(out)
	return out, nil
}

var chartDateCoordinatePlan = swiftcall.Plan{
	Symbol:         "$s6Charts14PlottableValueV5value__4unit8calendarACy10Foundation4DateVGqd___AiG8CalendarV9ComponentOALSgtAIRszSyRd__lFZ",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		chartScaleArg(0, swiftcall.OwnershipBorrow),
		chartScaleArg(1, swiftcall.OwnershipBorrow),
		chartScaleArg(2, swiftcall.OwnershipBorrow),
		chartScaleArg(3, swiftcall.OwnershipBorrow),
	},
	Hidden: []swiftcall.ArgSpec{
		chartScaleArg(4, swiftcall.OwnershipNone),
		chartScaleArg(5, swiftcall.OwnershipNone),
	},
}
