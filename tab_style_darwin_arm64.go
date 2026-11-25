//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// CenterMultilineText centers each line of multiline text within v.
func (v View) CenterMultilineText() View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		ns := s.lib.TextAlignment()
		typ, err := ns.SwiftType()
		if err != nil {
			return nil, err
		}
		owned, err := s.lib.SwiftLibrary().NewValue(typ, func(dst unsafe.Pointer) error {
			return typ.InjectEnumTag(dst, 1) // TextAlignment.center
		})
		if err != nil {
			return nil, err
		}
		alignment, err := ns.AdoptSwiftValue(owned)
		if err != nil {
			owned.Close()
			return nil, err
		}
		defer alignment.Close()
		out, err := s.lib.MultilineTextAlignmentTextAlignment(inner, alignment)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}

// SecondaryForeground applies the second level of SwiftUI's hierarchical
// foreground style.
func (v View) SecondaryForeground() View {
	return v.hierarchicalForeground("$s7SwiftUI22HierarchicalShapeStyleV9secondaryACvgZ")
}

// TertiaryForeground applies the third level of SwiftUI's hierarchical
// foreground style.
func (v View) TertiaryForeground() View {
	return v.hierarchicalForeground("$s7SwiftUI22HierarchicalShapeStyleV8tertiaryACvgZ")
}

func (v View) hierarchicalForeground(symbol string) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		lib := s.lib.SwiftLibrary()
		typ, err := lib.TypeByAccessor("$s7SwiftUI22HierarchicalShapeStyleVMa")
		if err != nil {
			return nil, err
		}
		if layout := typ.Layout(); layout.Size != 4 || layout.Alignment != 4 || !layout.Trivial {
			return nil, fmt.Errorf("swiftui: unexpected hierarchical style layout: %+v", layout)
		}
		getter, err := lib.Bind(swiftcall.Plan{
			Symbol: symbol,
			Result: swiftcall.ResultSpec{Kind: swiftcall.ResultInt, Count: 1},
		})
		if err != nil {
			return nil, err
		}
		result, err := getter.Execute(0, 0, nil)
		if err != nil {
			return nil, err
		}
		style, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
			*(*uint32)(dst) = uint32(result.R1)
			return nil
		})
		if err != nil {
			return nil, err
		}
		defer style.Close()
		out, err := s.lib.ForegroundStyle(inner, swiftValue{style})
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return out, nil
	}}
}

// CircleStroke draws the stroke centered on the circle's boundary.
func CircleStroke(color Color, lineWidth float64) View {
	return shapeStroke(Circle(), color, lineWidth)
}

// RoundedRectangleStroke draws a stroke centered on the boundary of a rounded rectangle.
func RoundedRectangleStroke(cornerRadius float64, color Color, lineWidth float64) View {
	return shapeStroke(RoundedRectangle(cornerRadius), color, lineWidth)
}

func shapeStroke(shape View, color Color, lineWidth float64) View {
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		lib := s.lib.SwiftLibrary()
		rt, err := lib.Runtime()
		if err != nil {
			return nil, err
		}
		base, err := shape.materialize(s)
		if err != nil {
			return nil, err
		}
		shapeType, err := base.SwiftType()
		if err != nil {
			return nil, err
		}
		shapeProto, err := s.lib.ShapeProtocol()
		if err != nil {
			return nil, err
		}
		shapeWitness, err := shapeType.WitnessTable(shapeProto)
		if err != nil {
			return nil, err
		}
		strokedAccessor, err := lib.Resolve("$s7SwiftUI13_StrokedShapeVMa")
		if err != nil {
			return nil, err
		}
		strokedType, err := rt.InstantiateGeneric(strokedAccessor, shapeType.Pointer(), shapeWitness)
		if err != nil {
			return nil, err
		}
		strokedWitness, err := strokedType.WitnessTable(shapeProto)
		if err != nil {
			return nil, err
		}
		style := s.lib.StrokeStyle().NewLineWidthLineCapLineJoinMiterLimitDashDashPhase(lineWidth, 0, 0, 10, nil, 0)
		if style == nil {
			return nil, s.valueError()
		}
		defer style.Close()
		stroke, err := lib.Bind(strokeShapePlan)
		if err != nil {
			return nil, err
		}
		stylePtr, err := style.SwiftValue().PointerFor(lib)
		if err != nil {
			return nil, err
		}
		ownedShape, err := base.SwiftValue().Clone()
		if err != nil {
			return nil, err
		}
		defer ownedShape.Close()
		shapePtr, err := ownedShape.PointerFor(lib)
		if err != nil {
			return nil, err
		}
		stroked, err := lib.NewValue(strokedType, func(dst unsafe.Pointer) error {
			args := []swiftcall.Arg{swiftcall.Int(uintptr(shapePtr)), swiftcall.Int(uintptr(stylePtr))}
			if _, err := stroke.Execute(0, uintptr(dst), args, shapeType.Pointer(), shapeWitness); err != nil {
				return err
			}
			ownedShape.Discard()
			style.SwiftValue().Discard()
			return nil
		})
		if err != nil {
			return nil, err
		}
		defer stroked.Close()
		c, err := color.materialize(s)
		if err != nil {
			return nil, err
		}
		colorType, err := c.SwiftType()
		if err != nil {
			return nil, err
		}
		styleProto, err := s.lib.ShapeStyleProtocol()
		if err != nil {
			return nil, err
		}
		colorWitness, err := colorType.WitnessTable(styleProto)
		if err != nil {
			return nil, err
		}
		viewAccessor, err := lib.Resolve("$s7SwiftUI10_ShapeViewVMa")
		if err != nil {
			return nil, err
		}
		resultType, err := rt.InstantiateGeneric(viewAccessor, strokedType.Pointer(), colorType.Pointer(), strokedWitness, colorWitness)
		if err != nil {
			return nil, err
		}
		copy, err := c.SwiftValue().Clone()
		if err != nil {
			return nil, err
		}
		defer copy.Close()
		out, err := assembleShapeOutline(lib, resultType, stroked, copy, strokedWitness, colorWitness)
		if err != nil {
			return nil, err
		}
		s.Track(out)
		return swiftValue{out}, nil
	}}
}

func assembleShapeOutline(lib *swiftgo.Library, resultType swiftruntime.Type, stroked, color *swiftgo.Value, strokedWitness, colorWitness uintptr) (*swiftgo.Value, error) {
	init, err := lib.Bind(shapeOutlinePlan)
	if err != nil {
		return nil, err
	}
	strokePtr, err := stroked.PointerFor(lib)
	if err != nil {
		return nil, err
	}
	colorPtr, err := color.PointerFor(lib)
	if err != nil {
		return nil, err
	}
	return lib.NewValue(resultType, func(dst unsafe.Pointer) error {
		// FillStyle defaults to (evenOdd: false, antialiased: true).
		args := []swiftcall.Arg{swiftcall.Int(uintptr(strokePtr)), swiftcall.Int(uintptr(colorPtr)), swiftcall.Uint16(0x100)}
		if _, err := init.Execute(0, uintptr(dst), args, stroked.Type().Pointer(), color.Type().Pointer(), strokedWitness, colorWitness); err != nil {
			return err
		}
		stroked.Discard()
		color.Discard()
		return nil
	})
}

// The Swift client IR uses these native initializers for the stroked content.
var strokeShapePlan = swiftcall.Plan{
	Symbol:         "$s7SwiftUI13_StrokedShapeV5shape5styleACyxGx_AA11StrokeStyleVtcfC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 1, Ownership: swiftcall.OwnershipTake},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 1, Stack: -1, Count: 1, Ownership: swiftcall.OwnershipTake},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 2, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 3, Stack: -1},
	},
	Result: swiftcall.ResultSpec{Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

var shapeOutlinePlan = swiftcall.Plan{
	Symbol:         "$s7SwiftUI10_ShapeViewV5shape5style9fillStyleACyxq_Gx_q_AA04FillH0VtcfC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 1, Ownership: swiftcall.OwnershipTake},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 1, Stack: -1, Count: 1, Ownership: swiftcall.OwnershipTake},
		{Kind: swiftcall.KindInt, Width: 2, Align: 2, Reg: 2, Stack: -1, Count: 1},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 3, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 4, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 5, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 6, Stack: -1},
	},
	Result: swiftcall.ResultSpec{Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}
