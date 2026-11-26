//go:build darwin && arm64

package charts3d

import (
	"fmt"
	"time"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/foundationdatebind"
	"github.com/tmc/swiftui/internal/viewcore"
)

type chart3DDate struct {
	millis int64
	unit   TimeUnit
}

// DateValue converts an instant to a millisecond-resolution Foundation
// Date for the x axis of PointMark. Charts chooses its default calendar.
func DateValue(label string, instant time.Time, unit TimeUnit) Value {
	return Value{Label: label, date: &chart3DDate{instant.UnixMilli(), unit}}
}

// XDateScale returns a modifier that applies a Date domain and scale to the x axis.
func XDateScale(domain DateDomain, scale ScaleType) swiftui.Modifier {
	return charts.XDateScale(domain, scale)
}

// YDateScale returns a modifier that applies a Date domain and scale to the y axis.
func YDateScale(domain DateDomain, scale ScaleType) swiftui.Modifier {
	return charts.YDateScale(domain, scale)
}

// ZDateScale returns a modifier that applies a Date domain and scale to the z axis.
func ZDateScale(domain DateDomain, scale ScaleType) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return applyChart3DScale(v, "Z", func(lib *swiftgo.Library) (*swiftgo.Value, uintptr, error) {
			return materializeDateDomain(lib, domain)
		}, scale)
	}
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

func materializeDateDomain(lib *swiftgo.Library, d DateDomain) (*swiftgo.Value, uintptr, error) {
	lowerMS, upperMS := d.Lower.UnixMilli(), d.Upper.UnixMilli()
	if lowerMS > upperMS {
		return nil, 0, fmt.Errorf("charts3d: chart date domain has reversed endpoints")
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
		return nil, 0, fmt.Errorf("charts3d: unexpected ClosedRange<Date> layout")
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

func materializeTimeUnit(lib *swiftgo.Library, unit TimeUnit) (*swiftruntime.ManagedValue, error) {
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

func (d chart3DDate) materialize(s *viewcore.Scope, c *chartsbind.Library, label string) (*swiftgo.Value, error) {
	lib := c.SwiftLibrary()
	date, err := chartDate(d.millis)
	if err != nil {
		return nil, err
	}
	defer date.Close()
	unit, err := materializeTimeUnit(lib, d.unit)
	if err != nil {
		return nil, err
	}
	defer unit.Destroy()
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
	call, err := lib.Bind(chart3DDateCoordinatePlan)
	if err != nil {
		return nil, err
	}
	out, err := lib.NewValue(outType, func(dst unsafe.Pointer) error {
		return text.Borrow(func(name unsafe.Pointer) error {
			return date.SwiftValue().Borrow(func(value unsafe.Pointer) error {
				args := []swiftcall.Arg{
					swiftcall.Int(uintptr(name)),
					swiftcall.Int(uintptr(value)),
					swiftcall.Int(uintptr(unit.Pointer())),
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

// The compiler lowers each explicit argument to borrowed storage, including
// Date and the resilient Calendar.Component enum. String's metadata and
// StringProtocol witness follow.
var chart3DDateCoordinatePlan = swiftcall.Plan{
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
