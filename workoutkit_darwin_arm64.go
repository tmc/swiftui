//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/workoutkitbind"
)

// WorkoutPlan is an owned WorkoutKit plan. Obtain it with [DecodeWorkoutPlan]
// and close it after all views using the plan have finished rendering.
type WorkoutPlan struct {
	value *workoutkitbind.WorkoutPlan
	lib   *workoutkitbind.Library
}

// Close releases the plan. Close is idempotent and safe to call on a nil or
// already-closed plan.
func (p *WorkoutPlan) Close() error {
	if p == nil || (p.value == nil && p.lib == nil) {
		return nil
	}
	val, lib := p.value, p.lib
	p.value, p.lib = nil, nil
	var valErr, libErr error
	if val != nil {
		valErr = val.Close()
	}
	if lib != nil {
		libErr = lib.Close()
	}
	return errors.Join(valErr, libErr)
}

// DecodeWorkoutPlan reads bytes produced by WorkoutKit.WorkoutPlan's
// dataRepresentation. WorkoutKit is available on macOS 15 and later.
func DecodeWorkoutPlan(data []byte) (*WorkoutPlan, error) {
	lib, err := workoutkitbind.OpenPath("/System/Library/Frameworks/WorkoutKit.framework/WorkoutKit")
	if err != nil {
		return nil, err
	}
	value, err := decodeWorkoutPlan(lib, data)
	if err != nil {
		_ = lib.Close()
		return nil, fmt.Errorf("swiftui: decode workout plan: %w", err)
	}
	return &WorkoutPlan{value: value, lib: lib}, nil
}

func decodeWorkoutPlan(lib *workoutkitbind.Library, data []byte) (*workoutkitbind.WorkoutPlan, error) {
	copied, err := copyWorkoutData(lib, data)
	if err != nil {
		return nil, err
	}
	defer copied.Close()
	return lib.WorkoutPlan().NewFrom(copied)
}

func copyWorkoutData(lib *workoutkitbind.Library, data []byte) (*workoutkitbind.Data, error) {
	var empty byte
	src := &empty
	if len(data) > 0 {
		src = &data[0]
	}
	var pin runtime.Pinner
	pin.Pin(src)
	defer pin.Unpin()
	value := lib.Data().CopyBytes(uint64(uintptr(unsafe.Pointer(src))), len(data))
	if value == nil {
		if err := lib.Err(); err != nil {
			return nil, err
		}
		return nil, swiftgo.ErrClosed
	}
	return value, nil
}

// WorkoutPreview returns WorkoutKit's native preview view for plan. A nil
// plan produces an empty view. The presentation binding is constant true; the
// system chooses what renders on macOS.
func WorkoutPreview(plan *WorkoutPlan) View {
	if plan == nil {
		return Empty()
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		v, err := materializeWorkoutPreview(s, plan)
		if err != nil {
			return nil, fmt.Errorf("swiftui: workout preview: %w", err)
		}
		s.Track(v)
		return swiftValue{v}, nil
	}}
}

func materializeWorkoutPreview(s *Scope, plan *WorkoutPlan) (*swiftgo.Value, error) {
	if plan.value == nil || !plan.value.SwiftValue().Type().Valid() {
		return nil, swiftgo.ErrClosed
	}
	lib, err := workoutkitbind.Open()
	if err != nil {
		return nil, err
	}
	defer lib.Close()

	// WorkoutKit owns the decoder and the SwiftUI overlay owns the modifier.
	// The generated wrappers require arguments from their own library.
	copied, err := copySwiftValue(lib.SwiftLibrary(), plan.value.SwiftValue())
	if err != nil {
		return nil, err
	}
	localPlan, err := lib.WorkoutPlan().AdoptSwiftValue(copied)
	if err != nil {
		_ = copied.Close()
		return nil, err
	}
	defer localPlan.Close()
	color := lib.Color().Clear()
	if color == nil {
		if err := lib.Err(); err != nil {
			return nil, err
		}
		return nil, swiftgo.ErrClosed
	}
	defer color.Close()
	binding, err := workoutPresentationBinding(lib)
	if err != nil {
		return nil, err
	}
	defer binding.Close()
	preview, err := lib.WorkoutPreview(color, localPlan, binding)
	if err != nil {
		return nil, err
	}
	defer preview.Close()

	// Affiliate the opaque value with the active render runtime so SwiftUI
	// can compose it with sibling views constructed by the same scope.
	return copySwiftValue(s.lib.SwiftLibrary(), preview.SwiftValue())
}

func workoutPresentationBinding(lib *workoutkitbind.Library) (*workoutkitbind.BindingBool, error) {
	native := lib.SwiftLibrary()
	typ, err := native.TypeByMangledName("Sb")
	if err != nil {
		return nil, err
	}
	yes, err := native.NewValue(typ, func(dst unsafe.Pointer) error {
		*(*bool)(dst) = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	defer yes.Close()
	binding, err := lib.Binding().Constant(swiftValue{yes})
	if err != nil {
		return nil, err
	}
	boolBinding, err := lib.BindingBool().AdoptSwiftValue(binding.SwiftValue())
	if err != nil {
		_ = binding.Close()
		return nil, err
	}
	return boolBinding, nil
}
