//go:build darwin && arm64

package pure

import (
	"fmt"
	"unsafe"

	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

// RoundedSystemFont returns the system font with the rounded design.
func RoundedSystemFont(size float64, weight Weight) Font {
	return Font{build: func(s *Scope) (*swiftui.Font, error) {
		out, err := roundedSystemFont(s, size, weight)
		if err != nil {
			return nil, fmt.Errorf("ui: rounded system font: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// The compiler lowers Font.system(size:weight:design:) to
// swiftcc ptr(double, i64, i8, ptr). The optional design borrows storage.
var systemFontPlan = swiftcall.Plan{
	Symbol: "$s7SwiftUI4FontV6system4size6weight6designAC12CoreGraphics7CGFloatV_AC6WeightVSgAC6DesignOSgtFZ",
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindFloat, Width: 8, Align: 8, Reg: 0, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 2},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 2, Stack: -1, Ownership: swiftcall.OwnershipBorrow},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultInt, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupRelease},
}

func roundedSystemFont(s *Scope, size float64, weight Weight) (*swiftui.Font, error) {
	lib := s.lib.SwiftLibrary()
	bound, err := lib.Bind(systemFontPlan)
	if err != nil {
		return nil, err
	}
	w := fontWeight(s.lib.FontWeight(), weight)
	if w == nil {
		return nil, s.valueError()
	}
	defer w.Close()
	weightValue, err := lib.WrapOptionalValue(w.SwiftValue().Type(), w.SwiftValue())
	if err != nil {
		return nil, err
	}
	defer weightValue.Destroy()
	if weightValue.Type().Layout().Size != 9 {
		return nil, fmt.Errorf("unexpected optional font weight size")
	}

	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	designType, err := lib.TypeByAccessor("$s7SwiftUI4FontV6DesignOMa")
	if err != nil {
		return nil, err
	}
	tag, err := lib.EnumCaseTag("$s7SwiftUI4FontV6DesignO7roundedyA2EmFWC")
	if err != nil {
		return nil, err
	}
	rounded, err := swiftruntime.NewEnumEmpty(designType, tag)
	if err != nil {
		return nil, err
	}
	defer rounded.Destroy()
	design, err := rt.NewOptionalSome(rounded)
	if err != nil {
		return nil, err
	}
	defer design.Destroy()

	font := s.lib.Font()
	fontType, err := font.SwiftType()
	if err != nil {
		return nil, err
	}
	if fontType.Layout().Size != 8 {
		return nil, fmt.Errorf("unexpected system font size")
	}
	value, err := lib.NewValue(fontType, func(dst unsafe.Pointer) error {
		w := weightValue.Pointer()
		res, err := bound.Execute(0, 0, []swiftcall.Arg{
			swiftcall.Float64(size),
			{Kind: swiftcall.KindInt, Lo: *(*uintptr)(w), Hi: uintptr(*(*uint8)(unsafe.Add(w, 8)))},
			swiftcall.Int(uintptr(design.Pointer())),
		})
		if err != nil {
			return err
		}
		*(*uintptr)(dst) = res.R1
		return nil
	})
	if err != nil {
		return nil, err
	}
	result, err := font.AdoptSwiftValue(value)
	if err != nil {
		_ = value.Close()
	}
	return result, err
}
