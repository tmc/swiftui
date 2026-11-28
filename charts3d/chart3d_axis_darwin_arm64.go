//go:build darwin && arm64

package charts3d

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// XAxisLabel returns a modifier that sets the x axis label.
func XAxisLabel(text string, opts ...AxisLabelOption) swiftui.Modifier {
	return charts.XAxisLabel(text, opts...)
}

// YAxisLabel returns a modifier that sets the y axis label.
func YAxisLabel(text string, opts ...AxisLabelOption) swiftui.Modifier {
	return charts.YAxisLabel(text, opts...)
}

// ZAxisLabel returns a modifier that sets the z axis label.
func ZAxisLabel(text string, opts ...AxisLabelOption) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return applyChart3DAxisLabel(v, "Z", text, opts)
	}
}

func applyChart3DAxisLabel(v swiftui.View, axis, text string, opts []AxisLabelOption) swiftui.View {
	position := AnnotationAutomatic
	var alignment *swiftui.Alignment
	var spacing *float64
	for _, opt := range opts {
		if opt.Position != nil {
			position = *opt.Position
		}
		if opt.Alignment != nil {
			alignment = opt.Alignment
		}
		if opt.Spacing != nil {
			spacing = opt.Spacing
		}
	}
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if err := requireChart3D("axis label"); err != nil {
			return nil, err
		}
		c := chartsbind.Default()
		if err := c.Err(); err != nil {
			return nil, err
		}
		lib := c.SwiftLibrary()
		base, err := erasedChartView(s, lib, v)
		if err != nil {
			return nil, err
		}
		defer base.Close()
		label, err := viewcore.BoxSwiftString(s, text)
		if err != nil {
			return nil, err
		}
		pos, err := chartCameraPresetValue(lib, "$s6Charts18AnnotationPositionV", annotationPositionGetter(position))
		if err != nil {
			return nil, err
		}
		defer pos.Close()
		stringType, err := lib.TypeByMangledName("SS")
		if err != nil {
			return nil, err
		}
		stringProtocol, err := s.Lib().Protocol("$sSyMp")
		if err != nil {
			return nil, err
		}
		witness, err := stringType.WitnessTable(stringProtocol)
		if err != nil {
			return nil, err
		}

		alignmentTag, spacingTag := uintptr(1), uintptr(1)
		var horizontal, vertical, spacingBits uintptr
		if alignment != nil {
			value, err := viewcore.MaterializeAlignment(s, *alignment)
			if err != nil {
				return nil, err
			}
			owned := value.SwiftValue()
			layout := owned.Type().Layout()
			if layout.Size != 16 || layout.Alignment != 8 || !layout.Trivial {
				return nil, fmt.Errorf("charts3d: unexpected Alignment layout: %+v", layout)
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
	})
}

func chartAxisLabelPlan(axis string) swiftcall.Plan {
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

func annotationPositionGetter(p AnnotationPosition) string {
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
