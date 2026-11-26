//go:build darwin && arm64

package translation

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftgo/swiftstring"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

const translationPresentationSymbol = "$s7SwiftUI4ViewP013_Translation_aB0E23translationPresentation11isPresented4text16attachmentAnchor9arrowEdge17replacementActionQrAA7BindingVySbG_SSAA017PopoverAttachmentK0OAA0M0OySScSgtF"

type translationOverlay struct {
	apply      *swiftgo.BoundPlan
	descriptor uintptr
}

var loadTranslationOverlay = sync.OnceValues(func() (translationOverlay, error) {
	lib, err := swiftgo.Open("/System/Library/Frameworks/_Translation_SwiftUI.framework/_Translation_SwiftUI")
	if err != nil {
		return translationOverlay{}, err
	}
	apply, err := lib.Bind(translationPresentationPlan)
	if err != nil {
		lib.Close()
		return translationOverlay{}, err
	}
	desc, err := lib.Resolve(translationPresentationSymbol + "QOMQ")
	if err != nil {
		lib.Close()
		return translationOverlay{}, err
	}
	return translationOverlay{apply: apply, descriptor: desc}, nil
})

// Presentation requests the system translation overlay for text.
// The presentation uses a constant true binding, the view's bounds as its
// attachment rectangle, the top edge, and no replacement action.
func Presentation(view swiftui.Viewable, text string) swiftui.View {
	return translationPresentation(view, text, true)
}

func translationPresentation(view swiftui.Viewable, text string, presented bool) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if view == nil {
			return nil, fmt.Errorf("translation: presentation: nil content")
		}
		result, err := buildTranslationPresentation(s, view, text, presented)
		if err != nil {
			return nil, fmt.Errorf("translation: presentation: %w", err)
		}
		return result, nil
	})
}

// This plan mirrors the SDK's arm64 compiler output for the AnyView
// specialization. The optional replacement closure is nil in x7/sp+0.
// The Self metadata and View witness follow at sp+8 and sp+16.
var translationPresentationPlan = swiftcall.Plan{
	Symbol: translationPresentationSymbol, Self: swiftcall.SelfPointer, IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Count: 2, Reg: 0, Stack: -1, Ownership: swiftcall.OwnershipBorrow},
		{Kind: swiftcall.KindInt, Width: 1, Align: 1, Reg: 2, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Count: 2, Reg: 3, Stack: -1, Ownership: swiftcall.OwnershipBorrow},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 5, Stack: -1, Ownership: swiftcall.OwnershipBorrow},
		{Kind: swiftcall.KindInt, Width: 1, Align: 1, Reg: 6, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 7, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: -1, Stack: 0},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: -1, Stack: 1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: -1, Stack: 2},
	},
}

func buildTranslationPresentation(s *viewcore.Scope, view swiftui.Viewable, text string, presented bool) (swiftuibind.View, error) {
	overlay, err := loadTranslationOverlay()
	if err != nil {
		return nil, err
	}
	lib := s.SwiftLibrary()
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	content, err := viewcore.MaterializeView(s, view)
	if err != nil {
		return nil, err
	}
	receiver, err := s.Lib().AnyView().New(content)
	if err != nil {
		return nil, err
	}
	defer receiver.Close()
	self, err := receiver.SwiftValue().PointerFor(lib)
	if err != nil {
		return nil, err
	}
	meta, err := receiver.SwiftType()
	if err != nil {
		return nil, err
	}
	proto, err := s.Lib().ViewProtocol()
	if err != nil {
		return nil, err
	}
	witness, err := meta.WitnessTable(proto)
	if err != nil {
		return nil, err
	}
	resultType, err := rt.OpaqueType(overlay.descriptor, []uintptr{meta.Pointer(), witness}, 0)
	if err != nil {
		return nil, err
	}
	binding, err := viewcore.ConstantBoolBinding(s, presented)
	if err != nil {
		return nil, err
	}
	// The compiler lowers Binding<Bool> to its two reference words and
	// cached Bool. Guard the offsets used by that frozen specialization.
	if layout := binding.SwiftValue().Type().Layout(); layout.Size != 17 || layout.Alignment != 8 {
		return nil, fmt.Errorf("unexpected Binding<Bool> layout %+v", layout)
	}
	anchor, err := translationBoundsAnchor(s, rt)
	if err != nil {
		return nil, err
	}
	defer anchor.Close()
	anchorPtr, err := anchor.PointerFor(lib)
	if err != nil {
		return nil, err
	}
	str, err := translationCString(text)
	if err != nil {
		return nil, err
	}
	defer str.Release()
	var result *swiftgo.Value
	err = binding.SwiftValue().BorrowFor(lib, func(p unsafe.Pointer) error {
		words := (*[2]uintptr)(p)
		args := []swiftcall.Arg{
			{Kind: swiftcall.KindInt, Lo: words[0], Hi: words[1]},
			swiftcall.Uint8(*(*uint8)(unsafe.Add(p, 16))),
			{Kind: swiftcall.KindInt, Lo: uintptr(str.CountAndFlags), Hi: str.Object},
			swiftcall.Int(uintptr(anchorPtr)),
			swiftcall.Uint8(0), // Edge.top, the compiler-emitted default.
			swiftcall.Int(0),
			swiftcall.Int(0),
		}
		var err error
		result, err = lib.NewValue(resultType, func(dst unsafe.Pointer) error {
			_, err := overlay.apply.Execute(uintptr(self), uintptr(dst), args, meta.Pointer(), witness)
			return err
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	defer result.Close()
	out, err := s.Lib().AnyView().New(viewcore.SwiftValue{Value: result})
	if err != nil {
		return nil, err
	}
	s.Track(out)
	return out, nil
}

// This is the SDK's client-emitted .rect(.bounds) default. The resilience
// witness and case tag come from the running SwiftUI image.
func translationBoundsAnchor(s *viewcore.Scope, rt *swiftruntime.Runtime) (*swiftgo.Value, error) {
	lib := s.SwiftLibrary()
	typ, err := s.Lib().PopoverAttachmentAnchor().SwiftType()
	if err != nil {
		return nil, err
	}
	addr, err := lib.Resolve("$s7SwiftUI23PopoverAttachmentAnchorO4rectyAcA0E0V6SourceVySo6CGRectV_GcACmFWC")
	if err != nil {
		return nil, err
	}
	tag, err := swiftruntime.EnumCaseTag(addr)
	if err != nil {
		return nil, err
	}
	bounds, err := lib.Bind(swiftcall.Plan{
		Symbol: "$s7SwiftUI6AnchorV6SourceVAASo6CGRectVRszlE6boundsAEyAG_GvgZ",
		Result: swiftcall.ResultSpec{Kind: swiftcall.ResultInt, Ownership: swiftcall.OwnershipTake},
	})
	if err != nil {
		return nil, err
	}
	return lib.NewValue(typ, func(dst unsafe.Pointer) error {
		payload, err := bounds.Execute(0, 0, nil)
		if err != nil {
			return err
		}
		*(*uintptr)(dst) = payload.R1
		if err := typ.InjectEnumTag(dst, tag); err != nil {
			rt.Release(payload.R1)
			return err
		}
		return nil
	})
}

var translationCStringPlan = sync.OnceValues(func() (*swiftgo.BoundPlan, error) {
	lib, err := swiftgo.Open("/usr/lib/swift/libswiftCore.dylib")
	if err != nil {
		return nil, err
	}
	plan, err := lib.Bind(swiftcall.Plan{
		Symbol: "$sSS7cStringSSSPys4Int8VG_tcfC",
		Args: []swiftcall.ArgSpec{
			{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Ownership: swiftcall.OwnershipBorrow},
		},
		Result: swiftcall.ResultSpec{Kind: swiftcall.ResultInt, Count: 2, Ownership: swiftcall.OwnershipTake},
	})
	if err != nil {
		lib.Close()
	}
	return plan, err
})

// Use the bridge's exact String initializer, including its NUL boundary and
// Swift's native malformed UTF-8 repair semantics.
func translationCString(text string) (swiftstring.String, error) {
	plan, err := translationCStringPlan()
	if err != nil {
		return swiftstring.String{}, err
	}
	input := append([]byte(text), 0)
	var pin runtime.Pinner
	pin.Pin(&input[0])
	defer pin.Unpin()
	out, err := plan.Execute(0, 0, []swiftcall.Arg{swiftcall.Int(uintptr(unsafe.Pointer(&input[0])))})
	if err != nil {
		return swiftstring.String{}, err
	}
	return swiftstring.String{CountAndFlags: uint64(out.R1), Object: out.R2}, nil
}
