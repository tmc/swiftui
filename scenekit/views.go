//go:build darwin && arm64

package scenekit

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftmainloop"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// SceneView owns a reference to an AppKit SceneKit scene and renders it using
// SwiftUI's SceneView. Construct, render, and close on the macOS main thread.
type SceneView struct {
	scene   objc.ID
	options int32
}

// NewView retains scene for use in a SwiftUI hierarchy and uses the SDK
// initializer's default rendering settings.
func NewView(scene objc.ID) (*SceneView, error) {
	return NewViewWithOptions(scene, 0)
}

// NewViewWithOptions retains scene and forwards the Swift SceneView options'
// raw bits. The caller may release its own scene reference afterward.
func NewViewWithOptions(scene objc.ID, options SceneViewOption) (*SceneView, error) {
	if !swiftmainloop.OnMainThread() {
		return nil, fmt.Errorf("scenekit: SceneView: %w", swiftui.ErrMainThread)
	}
	if _, err := loadSceneView(); err != nil {
		return nil, err
	}
	if scene == 0 || !objc.Send[bool](scene, objc.RegisterName("isKindOfClass:"), objc.ID(objc.GetClass("SCNScene"))) {
		return nil, fmt.Errorf("scenekit: SceneView requires an SCNScene")
	}
	scene.Send(objc.RegisterName("retain"))
	return &SceneView{scene: scene, options: int32(options)}, nil
}

// Close releases the scene reference owned by v. A live SwiftUI value that
// already retained the scene continues to own its reference.
func (v *SceneView) Close() error {
	if v == nil || v.scene == 0 {
		return nil
	}
	if !swiftmainloop.OnMainThread() {
		return fmt.Errorf("scenekit: SceneView: %w", swiftui.ErrMainThread)
	}
	scene := v.scene
	v.scene = 0
	scene.Send(objc.RegisterName("release"))
	return nil
}

type sceneViewEntry struct {
	initializer, optionsInitializer uintptr
	sceneMeta, optionsMeta          uintptr
}

var loadSceneView = sync.OnceValues(func() (sceneViewEntry, error) {
	lib, err := purego.Dlopen("/System/Library/Frameworks/_SceneKit_SwiftUI.framework/Versions/A/_SceneKit_SwiftUI", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return sceneViewEntry{}, fmt.Errorf("scenekit: open SceneKit SwiftUI overlay: %w", err)
	}
	var entry sceneViewEntry
	for _, symbol := range []struct {
		name string
		dst  *uintptr
	}{
		{sceneViewPlan.Symbol, &entry.initializer},
		{sceneViewOptionsPlan.Symbol, &entry.optionsInitializer},
		{"$s17_SceneKit_SwiftUI0A4ViewVN", &entry.sceneMeta},
		{"$s17_SceneKit_SwiftUI0A4ViewV7OptionsVN", &entry.optionsMeta},
	} {
		*symbol.dst, err = purego.Dlsym(lib, symbol.name)
		if err != nil {
			return sceneViewEntry{}, fmt.Errorf("scenekit: SceneView symbol %s: %w", symbol.name, err)
		}
	}
	return entry, nil
})

// Plans extracted by SwiftGen from SDK SceneView and resilient Options
// initializer declarations. In the legacy convenience form the two
// remaining class optionals and the Objective-C delegate are typed nil.
var sceneViewOptionsPlan = swiftcall.Plan{
	Symbol:         "$s17_SceneKit_SwiftUI0A4ViewV7OptionsV8rawValueAESi_tcfC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 1},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

var sceneViewPlan = swiftcall.Plan{
	Symbol:         "$s17_SceneKit_SwiftUI0A4ViewV5scene07pointOfE07options24preferredFramesPerSecond16antialiasingMode8delegate9techniqueACSo8SCNSceneCSg_So7SCNNodeCSgAC7OptionsVSiSo015SCNAntialiasingO0VSo0R16RendererDelegate_pSgSo12SCNTechniqueCSgtcfC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 1, Ownership: swiftcall.OwnershipTake},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 1, Stack: -1, Count: 1, Ownership: swiftcall.OwnershipTake},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 2, Stack: -1, Count: 1, Ownership: swiftcall.OwnershipTake},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 3, Stack: -1, Count: 1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 4, Stack: -1, Count: 1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 5, Stack: -1, Count: 1, Ownership: swiftcall.OwnershipTake},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 6, Stack: -1, Count: 1, Ownership: swiftcall.OwnershipTake},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

// View returns a SwiftUI view that renders v.
func (v *SceneView) View() swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if v == nil || v.scene == 0 {
			return nil, swiftgo.ErrClosed
		}
		entry, err := loadSceneView()
		if err != nil {
			return nil, err
		}
		lib := s.SwiftLibrary()
		rt, err := lib.Runtime()
		if err != nil {
			return nil, err
		}
		optionsType, err := rt.TypeFromPointer(entry.optionsMeta)
		if err != nil {
			return nil, err
		}
		sceneType, err := rt.TypeFromPointer(entry.sceneMeta)
		if err != nil {
			return nil, err
		}
		options, err := swiftruntime.NewManagedValue(optionsType)
		if err != nil {
			return nil, err
		}
		defer options.Destroy()
		if _, err := sceneViewOptionsPlan.Execute(entry.optionsInitializer, 0, uintptr(options.Pointer()),
			[]swiftcall.Arg{swiftcall.Int(uintptr(v.options))}); err != nil {
			return nil, err
		}
		options.SetInitialized()
		out, err := lib.NewValue(sceneType, func(dst unsafe.Pointer) error {
			scene := v.scene.Send(objc.RegisterName("retain"))
			// The compiler client's convenience call passes 60 frames/s,
			// multisampling4X (raw value 2), and nil auxiliary objects.
			args := []swiftcall.Arg{
				swiftcall.Int(uintptr(scene)), swiftcall.Int(0),
				swiftcall.Int(uintptr(options.Pointer())),
				swiftcall.Int(60), swiftcall.Int(2), swiftcall.Int(0), swiftcall.Int(0),
			}
			if _, err := sceneViewPlan.Execute(entry.initializer, 0, uintptr(dst), args); err != nil {
				scene.Send(objc.RegisterName("release"))
				return err
			}
			options.Discard()
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("scenekit: construct SwiftUI SceneView: %w", err)
		}
		s.Track(out)
		return viewcore.SwiftValue{Value: out}, nil
	})
}
