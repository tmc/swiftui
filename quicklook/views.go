//go:build darwin && arm64

package quicklook

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftgo/swiftstring"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

const quickLookPreviewSymbol = "$s7SwiftUI4ViewP011_QuickLook_aB0E05quickE7PreviewyQrAA7BindingVy10Foundation3URLVSgGF"

// The SwiftGen-extracted plan for View.quickLookPreview(Binding<URL?>).
var quickLookPreviewPlan = swiftcall.Plan{
	Symbol: quickLookPreviewSymbol,
	Self:   swiftcall.SelfPointer, IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 1, Ownership: swiftcall.OwnershipBorrow},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 1, Stack: -1, Count: 1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 2, Stack: -1, Count: 1},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

var quickLookURLInit = swiftcall.Plan{
	Symbol:         "$s10Foundation3URLV15fileURLWithPathACSSh_tcfC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

var quickLookURLPath = swiftcall.Plan{
	Symbol: "$s10Foundation3URLV4pathSSvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultInt, Count: 2, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupRelease},
}

type quickLookEntry struct {
	function, result uintptr
}

var loadQuickLook = sync.OnceValues(func() (quickLookEntry, error) {
	lib, err := purego.Dlopen("/System/Library/Frameworks/_QuickLook_SwiftUI.framework/Versions/A/_QuickLook_SwiftUI", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return quickLookEntry{}, err
	}
	function, err := purego.Dlsym(lib, quickLookPreviewSymbol)
	if err != nil {
		return quickLookEntry{}, err
	}
	result, err := purego.Dlsym(lib, quickLookPreviewSymbol+"QOMQ")
	if err != nil {
		return quickLookEntry{}, err
	}
	return quickLookEntry{function: function, result: result}, nil
})

// Preview presents the selected file from view using SwiftUI's Quick Look
// presentation. An empty item dismisses the preview. SwiftUI writes an empty
// string into item when the user closes it. [swiftui.ConstantBinding] supplies
// a fixed selection.
func Preview(view swiftui.Viewable, item swiftui.Binding[string]) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		target := view
		if target == nil {
			target = swiftui.Empty()
		}
		base, err := viewcore.MaterializeView(s, target)
		if err != nil {
			return nil, err
		}
		entry, err := loadQuickLook()
		if err != nil {
			return nil, fmt.Errorf("quicklook: Quick Look overlay: %w", err)
		}
		viewType, err := base.SwiftType()
		if err != nil {
			return nil, err
		}
		viewProto, err := s.Lib().ViewProtocol()
		if err != nil {
			return nil, err
		}
		viewWitness, err := viewType.WitnessTable(viewProto)
		if err != nil {
			return nil, err
		}
		lib := s.SwiftLibrary()
		baseValue := base.SwiftValue()
		basePtr, err := baseValue.PointerFor(lib)
		if err != nil {
			return nil, err
		}
		rt, err := lib.Runtime()
		if err != nil {
			return nil, err
		}
		binding, err := quickLookBinding(s, lib, rt, item)
		if err != nil {
			return nil, err
		}
		defer binding.Close()
		bindingValue := binding.SwiftValue()
		ptr, err := bindingValue.PointerFor(lib)
		if err != nil {
			return nil, err
		}
		hidden := []uintptr{viewType.Pointer(), viewWitness}
		typ, err := rt.OpaqueType(entry.result, hidden, 0)
		if err != nil {
			return nil, fmt.Errorf("quicklook: Quick Look result metadata: %w", err)
		}
		out, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
			_, err := quickLookPreviewPlan.Execute(entry.function, uintptr(basePtr), uintptr(dst),
				[]swiftcall.Arg{swiftcall.Int(uintptr(ptr))}, hidden...)
			runtime.KeepAlive(baseValue)
			runtime.KeepAlive(bindingValue)
			return err
		})
		if err != nil {
			return nil, fmt.Errorf("quicklook: Quick Look preview: %w", err)
		}
		s.Track(out)
		return viewcore.SwiftValue{Value: out}, nil
	})
}

// PreviewModifier returns a [swiftui.Modifier] that applies [Preview] for item.
func PreviewModifier(item swiftui.Binding[string]) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return Preview(v, item)
	}
}

func quickLookBinding(s *viewcore.Scope, lib *swiftgo.Library, rt *swiftruntime.Runtime, item swiftui.Binding[string]) (*swiftuibind.Binding[swiftuibind.SwiftValue], error) {
	elem, err := s.Lib().URL().SwiftType()
	if err != nil {
		return nil, err
	}
	initURL, err := rt.Symbol(quickLookURLInit.Symbol)
	if err != nil {
		return nil, err
	}
	readPath, err := rt.Symbol(quickLookURLPath.Symbol)
	if err != nil {
		return nil, err
	}
	get := func() (swiftuibind.SwiftValue, error) {
		return quickLookItem(lib, rt, elem, initURL, item.Get())
	}
	seed, err := get()
	if err != nil {
		return nil, err
	}
	defer seed.SwiftValue().Close()
	return s.Lib().Binding().NewGetSet(swiftuibind.EscapingValueBuilder[swiftuibind.SwiftValue]{
		Fallback: seed, BuildOwned: get,
	}, func(p unsafe.Pointer) error {
		tag, err := elem.SinglePayloadTag(p, 1)
		if err != nil {
			return err
		}
		if tag == 1 {
			item.Set("")
			return nil
		}
		res, err := quickLookURLPath.Execute(readPath, uintptr(p), 0, nil)
		if err != nil {
			return err
		}
		text := swiftstring.String{CountAndFlags: uint64(res.R1), Object: res.R2}
		defer text.Release()
		path, err := text.GoString()
		if err != nil {
			return err
		}
		item.Set(path)
		return nil
	})
}

func quickLookItem(lib *swiftgo.Library, rt *swiftruntime.Runtime, elem swiftruntime.Type, initURL uintptr, path string) (swiftuibind.SwiftValue, error) {
	var value *swiftruntime.ManagedValue
	var err error
	if path == "" {
		value, err = rt.NewOptionalNone(elem)
	} else {
		value, err = quickLookSome(rt, elem, initURL, path)
	}
	if err != nil {
		return nil, err
	}
	raw, err := lib.Adopt(value)
	if err != nil {
		_ = value.Destroy()
		return nil, err
	}
	return viewcore.SwiftValue{Value: raw}, nil
}

func quickLookSome(rt *swiftruntime.Runtime, elem swiftruntime.Type, initURL uintptr, path string) (*swiftruntime.ManagedValue, error) {
	if strings.IndexByte(path, 0) >= 0 {
		return nil, fmt.Errorf("quicklook: Quick Look path contains NUL")
	}
	text, err := swiftstring.FromUTF8(path)
	if err != nil {
		return nil, err
	}
	defer text.Release()
	value, err := swiftruntime.NewManagedValue(elem)
	if err != nil {
		return nil, err
	}
	defer value.Destroy()
	args := []swiftcall.Arg{{Kind: swiftcall.KindInt, Lo: uintptr(text.CountAndFlags), Hi: text.Object}}
	if _, err := quickLookURLInit.Execute(initURL, 0, uintptr(value.Pointer()), args); err != nil {
		return nil, err
	}
	runtime.KeepAlive(value)
	value.SetInitialized()
	return rt.NewOptionalSomeTake(value)
}
