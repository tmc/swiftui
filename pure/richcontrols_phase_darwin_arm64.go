//go:build darwin && arm64

package pure

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftgo/swiftruntime"
	sdk "github.com/tmc/swiftui/pure/internal/swiftuibind"
)

//go:embed richcontrols_phase_plan.gen.json
var asyncPhasePlanData []byte

var asyncPhasePlans = sync.OnceValues(func() (map[string]swiftcall.Plan, error) {
	var plans map[string]swiftcall.Plan
	err := json.Unmarshal(asyncPhasePlanData, &plans)
	return plans, err
})

// ContentMode specifies how an image meets the size proposed by its parent.
type ContentMode = sdk.ContentMode

const (
	ContentModeFit  = sdk.ContentModeFit
	ContentModeFill = sdk.ContentModeFill
)

// AsyncImageContentMode shows a progress indicator while loading, a resized
// image on success, and a warning symbol if the request fails.
func AsyncImageContentMode(address string, mode ContentMode) View {
	return View{build: func(s *Scope) (sdk.View, error) {
		if mode != ContentModeFit && mode != ContentModeFill {
			return nil, fmt.Errorf("ui: invalid async image content mode %d", mode)
		}
		plans, err := asyncPhasePlans()
		if err != nil {
			return nil, err
		}
		u, err := richControlPlans()
		if err != nil {
			return nil, err
		}
		url, err := richURL(s, u["url"], address)
		if err != nil {
			return nil, err
		}
		if url == nil {
			return ImageSystem("photo").view().Materialize(s)
		}
		defer url.Close()
		lib := s.lib.SwiftLibrary()
		rt, err := lib.Runtime()
		if err != nil {
			return nil, err
		}
		urlType, err := lib.TypeByMangledName("10Foundation3URLV")
		if err != nil {
			return nil, err
		}
		optional, err := lib.WrapOptionalValue(urlType, url)
		if err != nil {
			return nil, err
		}
		defer optional.Destroy()
		txn := s.lib.Transaction().NewAnimation(nil)
		if txn == nil {
			return nil, s.valueError()
		}
		defer txn.Close()
		txnVal := txn.SwiftValue()
		if txnVal.Type().Layout().Size != 8 {
			return nil, fmt.Errorf("unexpected transaction layout")
		}
		txnPtr, err := txnVal.Pointer()
		if err != nil {
			return nil, err
		}
		phase, err := lib.TypeByMangledName("7SwiftUI15AsyncImagePhaseO")
		if err != nil {
			return nil, err
		}

		cbLib := sdk.Default()
		cbSwift := cbLib.SwiftLibrary()
		viewType, err := cbLib.AnyView().SwiftType()
		if err != nil {
			return nil, err
		}
		witness, err := cbLib.ViewProtocol()
		if err != nil {
			return nil, err
		}
		wt, err := viewType.WitnessTable(witness)
		if err != nil {
			return nil, err
		}
		image, err := cbSwift.Bind(plans["image"])
		if err != nil {
			return nil, err
		}
		failure, err := cbSwift.Bind(plans["error"])
		if err != nil {
			return nil, err
		}
		resize, err := cbSwift.Bind(plans["resize"])
		if err != nil {
			return nil, err
		}
		resizeType, err := cbSwift.TypeByAccessor("$s7SwiftUI5ImageV12ResizingModeOMa")
		if err != nil {
			return nil, err
		}
		stretch, err := cbSwift.EnumCaseTag("$s7SwiftUI5ImageV12ResizingModeO7stretchyA2EmFWC")
		if err != nil {
			return nil, err
		}
		imageType, err := cbLib.Image().SwiftType()
		if err != nil {
			return nil, err
		}
		errorOptional, err := cbSwift.TypeByMangledName("s5Error_pSg")
		if err != nil {
			return nil, err
		}
		cbRuntime, err := cbSwift.Runtime()
		if err != nil {
			return nil, err
		}
		imageOptional, err := cbRuntime.OptionalType(imageType)
		if err != nil {
			return nil, err
		}
		if imageOptional.Layout().Size != 8 || errorOptional.Layout().Size != 8 {
			return nil, fmt.Errorf("unexpected phase getter layouts %v / %v", imageOptional.Layout(), errorOptional.Layout())
		}
		write := func(dst unsafe.Pointer, child sdk.View) error {
			view, err := cbLib.AnyView().New(child)
			if err != nil {
				return err
			}
			defer view.Close()
			return view.SwiftValue().Borrow(func(src unsafe.Pointer) error { return viewType.Copy(dst, src) })
		}
		empty := func(dst unsafe.Pointer) error {
			scope := NewScope(cbLib)
			defer scope.Close()
			v, err := Empty().Materialize(scope)
			if err != nil {
				return err
			}
			return write(dst, v)
		}
		call, err := swiftclosure.LendEscapingValueFunc(phase, viewType, swiftclosure.Borrow, empty,
			func(dst, phasePtr unsafe.Pointer) error {
				img, ok, err := cbSwift.NewOptionalValue(imageType, func(dst unsafe.Pointer) error {
					res, err := image.Execute(uintptr(phasePtr), 0, nil)
					if err == nil {
						*(*uintptr)(dst) = res.R1
					}
					return err
				})
				if err != nil {
					return err
				}
				if ok {
					defer img.Close()
					resizable, err := resizePhaseImage(cbSwift, resize, resizeType, stretch, img)
					if err != nil {
						return err
					}
					defer resizable.Close()
					fitted, err := cbLib.AspectRatioDefault(swiftValue{resizable}, mode)
					if err != nil {
						return err
					}
					defer fitted.Close()
					return write(dst, fitted)
				}
				errorValue, err := errorPhaseValue(cbSwift, errorOptional, failure, phasePtr)
				if err != nil {
					return err
				}
				defer errorValue.Close()
				var failed bool
				if err := errorValue.Borrow(func(ptr unsafe.Pointer) error {
					tag, err := errorOptional.EnumTag(ptr)
					failed = tag == 0
					return err
				}); err != nil {
					return err
				}
				if failed {
					v := cbLib.Image().NewSystemName("exclamationmark.triangle")
					if v == nil {
						if err := cbLib.Err(); err != nil {
							return err
						}
						return swiftgo.ErrClosed
					}
					defer v.Close()
					return write(dst, v)
				}
				progress, err := cbLib.ProgressViewEmptyViewEmptyView().New()
				if err != nil {
					return err
				}
				defer progress.Close()
				return write(dst, progress)
			})
		if err != nil {
			return nil, err
		}
		defer call.Close()
		bound, err := lib.Bind(plans["init"])
		if err != nil {
			return nil, err
		}
		typeName, err := lib.TypeByMangledName("7SwiftUI10AsyncImageVyAA7AnyViewVG")
		if err != nil {
			return nil, err
		}
		val, err := lib.NewValue(typeName, func(dst unsafe.Pointer) error {
			context := call.RetainContext()
			if context == 0 {
				return swiftgo.ErrClosed
			}
			args := []swiftcall.Arg{
				swiftcall.Int(uintptr(optional.Pointer())), swiftcall.Float64(1), swiftcall.Int(*(*uintptr)(txnPtr)),
				{Kind: swiftcall.KindInt, Lo: call.Function(), Hi: context},
			}
			_, err := bound.Execute(0, uintptr(dst), args, viewType.Pointer(), wt)
			runtime.KeepAlive(txn)
			runtime.KeepAlive(optional)
			if err != nil {
				rt.Release(context)
				return err
			}
			optional.Disown()
			txnVal.Discard()
			call.Detach()
			return nil
		})
		if err != nil {
			return nil, err
		}
		s.Track(val)
		return swiftValue{val}, nil
	}}
}

func errorPhaseValue(lib *swiftgo.Library, typ swiftruntime.Type, failure *swiftgo.BoundPlan, phase unsafe.Pointer) (*swiftgo.Value, error) {
	return lib.NewValue(typ, func(dst unsafe.Pointer) error {
		res, err := failure.Execute(uintptr(phase), 0, nil)
		if err == nil {
			*(*uintptr)(dst) = res.R1
		}
		return err
	})
}

func resizePhaseImage(lib *swiftgo.Library, bound *swiftgo.BoundPlan, modeType swiftruntime.Type, tag uint32, image *swiftgo.Value) (*swiftgo.Value, error) {
	mode, err := swiftruntime.NewManagedValue(modeType)
	if err != nil {
		return nil, err
	}
	defer mode.Destroy()
	if err := mode.InjectEnumTag(tag); err != nil {
		return nil, err
	}
	return lib.NewValue(image.Type(), func(dst unsafe.Pointer) error {
		return image.Borrow(func(ptr unsafe.Pointer) error {
			result, err := bound.Execute(0, 0, []swiftcall.Arg{
				{Kind: swiftcall.KindFloat, Width: 8, Align: 8},
				swiftcall.Int(uintptr(mode.Pointer())),
				swiftcall.Int(*(*uintptr)(ptr)),
			})
			runtime.KeepAlive(mode)
			if err == nil {
				*(*uintptr)(dst) = result.R1
			}
			return err
		})
	})
}
