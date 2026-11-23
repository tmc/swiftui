//go:build darwin && arm64

package pure

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/pure/internal/chartsbind"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// AnnotationPosition controls the placement of a chart axis label.
type AnnotationPosition int32

const (
	AnnotationTop AnnotationPosition = iota
	AnnotationBottom
	AnnotationLeading
	AnnotationTrailing
	AnnotationOverlay
	AnnotationTopLeading
	AnnotationTopTrailing
	AnnotationBottomLeading
	AnnotationBottomTrailing
	AnnotationAutomatic
)

// AxisLabelOption changes the position, alignment, or spacing of a chart axis label.
type AxisLabelOption struct {
	position  *AnnotationPosition
	alignment *Alignment
	spacing   *float64
}

// AxisLabelPosition sets the position of a chart axis label.
func AxisLabelPosition(position AnnotationPosition) AxisLabelOption {
	return AxisLabelOption{position: &position}
}

// AxisLabelAlignment sets the alignment of a chart axis label.
func AxisLabelAlignment(alignment Alignment) AxisLabelOption {
	return AxisLabelOption{alignment: &alignment}
}

// AxisLabelSpacing sets the spacing of a chart axis label in points.
func AxisLabelSpacing(spacing float64) AxisLabelOption {
	return AxisLabelOption{spacing: &spacing}
}

// ChartXAxisLabel sets the x axis label.
func (v View) ChartXAxisLabel(text string, opts ...AxisLabelOption) View {
	return v.chartAxisLabel("X", text, opts)
}

// ChartYAxisLabel sets the y axis label.
func (v View) ChartYAxisLabel(text string, opts ...AxisLabelOption) View {
	return v.chartAxisLabel("Y", text, opts)
}

// ChartZAxisLabel sets the z axis label.
func (v View) ChartZAxisLabel(text string, opts ...AxisLabelOption) View {
	return v.chartAxisLabel("Z", text, opts)
}

func (v View) chartAxisLabel(axis, text string, opts []AxisLabelOption) View {
	position := AnnotationAutomatic
	var alignment *Alignment
	var spacing *float64
	for _, opt := range opts {
		if opt.position != nil {
			position = *opt.position
		}
		if opt.alignment != nil {
			alignment = opt.alignment
		}
		if opt.spacing != nil {
			spacing = opt.spacing
		}
	}
	return View{build: func(s *Scope) (swiftui.View, error) {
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
		label, err := boxSwiftString(s, text)
		if err != nil {
			return nil, err
		}
		pos, err := chartCameraPresetValue(lib, "$s6Charts18AnnotationPositionV", position.getter())
		if err != nil {
			return nil, err
		}
		defer pos.Close()
		stringType, err := lib.TypeByMangledName("SS")
		if err != nil {
			return nil, err
		}
		stringProtocol, err := s.lib.Protocol("$sSyMp")
		if err != nil {
			return nil, err
		}
		witness, err := stringType.WitnessTable(stringProtocol)
		if err != nil {
			return nil, err
		}

		// LLVM lowers Alignment? to two value words and an i8
		// discriminator, and CGFloat? to an i64 bit pattern and i8.
		// Both optionals use 0 for present and 1 for absent.
		alignmentTag, spacingTag := uintptr(1), uintptr(1)
		var horizontal, vertical, spacingBits uintptr
		if alignment != nil {
			value, err := alignment.materialize(s)
			if err != nil {
				return nil, err
			}
			owned := value.SwiftValue()
			layout := owned.Type().Layout()
			if layout.Size != 16 || layout.Alignment != 8 || !layout.Trivial {
				return nil, fmt.Errorf("ui: unexpected Alignment layout: %+v", layout)
			}
			if err := owned.Borrow(func(p unsafe.Pointer) error {
				horizontal, vertical = (*[2]uintptr)(p)[0], (*[2]uintptr)(p)[1]
				return nil
			}); err != nil {
				return nil, err
			}
			alignmentTag = 0
		}
		if spacing != nil {
			spacingBits, spacingTag = uintptr(math.Float64bits(*spacing)), 0
		}
		return callChartViewModifier(s, lib, base, chartAxisLabelPlan(axis), []uintptr{stringType.Pointer(), witness}, func(invoke func([]swiftcall.Arg) error) error {
			return label.Borrow(func(labelPtr unsafe.Pointer) error {
				return pos.Borrow(func(posPtr unsafe.Pointer) error {
					return invoke([]swiftcall.Arg{
						swiftcall.Int(uintptr(labelPtr)), swiftcall.Int(uintptr(posPtr)),
						swiftcall.Int(horizontal), swiftcall.Int(vertical), swiftcall.Int(alignmentTag),
						swiftcall.Int(spacingBits), swiftcall.Int(spacingTag),
					})
				})
			})
		})
	}}
}

func chartAxisLabelPlan(axis string) swiftcall.Plan {
	// After the seven explicit operands and Self metadata in x7, the
	// String metadata, View witness, and StringProtocol witness spill.
	return swiftcall.Plan{
		Symbol: "$s7SwiftUI4ViewP6ChartsE15chart" + axis + "AxisLabel_8position9alignment7spacingQrqd___AD18AnnotationPositionVAA9AlignmentVSg12CoreGraphics7CGFloatVSgtSyRd__lF",
		Self:   swiftcall.SelfPointer, IndirectResult: true,
		Args: []swiftcall.ArgSpec{
			chartScaleArg(0, swiftcall.OwnershipBorrow),
			chartScaleArg(1, swiftcall.OwnershipBorrow),
			chartScaleArg(2, swiftcall.OwnershipNone),
			chartScaleArg(3, swiftcall.OwnershipNone),
			{Reg: 4, Stack: -1, Width: 1, Align: 1},
			chartScaleArg(5, swiftcall.OwnershipNone),
			{Reg: 6, Stack: -1, Width: 1, Align: 1},
		},
		Hidden: []swiftcall.ArgSpec{
			chartScaleArg(7, swiftcall.OwnershipNone),
			{Reg: -1, Stack: 0, Width: 8, Align: 8},
			{Reg: -1, Stack: 1, Width: 8, Align: 8},
			{Reg: -1, Stack: 2, Width: 8, Align: 8},
		},
	}
}

func (p AnnotationPosition) getter() string {
	switch p {
	case AnnotationBottom:
		return "6bottomACvgZ"
	case AnnotationLeading:
		return "7leadingACvgZ"
	case AnnotationTrailing:
		return "8trailingACvgZ"
	case AnnotationOverlay:
		return "7overlayACvgZ"
	case AnnotationTopLeading:
		return "10topLeadingACvgZ"
	case AnnotationTopTrailing:
		return "11topTrailingACvgZ"
	case AnnotationBottomLeading:
		return "13bottomLeadingACvgZ"
	case AnnotationBottomTrailing:
		return "14bottomTrailingACvgZ"
	case AnnotationAutomatic:
		return "9automaticACvgZ"
	default:
		return "3topACvgZ"
	}
}
