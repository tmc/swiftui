//go:build darwin && arm64

package charts3d

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// CameraProjection selects the projection of a native three-dimensional chart.
type CameraProjection int32

const (
	CameraProjectionAutomatic CameraProjection = iota
	CameraProjectionOrthographic
	CameraProjectionPerspective
)

type cameraPosePreset int

const (
	chartPoseDefault cameraPosePreset = iota
	chartPoseFront
	chartPoseBack
	chartPoseTop
	chartPoseBottom
	chartPoseLeft
	chartPoseRight
)

// Pose describes the viewpoint of a three-dimensional chart.
type Pose struct {
	preset               cameraPosePreset
	custom               bool
	azimuth, inclination float64
}

var (
	PoseDefault = Pose{preset: chartPoseDefault}
	PoseFront   = Pose{preset: chartPoseFront}
	PoseBack    = Pose{preset: chartPoseBack}
	PoseTop     = Pose{preset: chartPoseTop}
	PoseBottom  = Pose{preset: chartPoseBottom}
	PoseLeft    = Pose{preset: chartPoseLeft}
	PoseRight   = Pose{preset: chartPoseRight}
)

// WithCameraProjection returns a modifier that applies the native chart projection.
// An unknown projection uses Apple's automatic projection.
func WithCameraProjection(projection CameraProjection) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartCameraModifier(v, chart3DProjectionSymbol, func(lib *swiftgo.Library) (*swiftgo.Value, error) {
			getter := "9automaticACvgZ"
			switch projection {
			case CameraProjectionOrthographic:
				getter = "12orthographicACvgZ"
			case CameraProjectionPerspective:
				getter = "11perspectiveACvgZ"
			}
			return chartCameraPresetValue(lib, "$s6Charts23Chart3DCameraProjectionV", getter)
		})
	}
}

// WithPose returns a modifier that applies the native chart viewpoint.
func WithPose(pose Pose) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartCameraModifier(v, chart3DPoseSymbol, pose.materialize)
	}
}

// NewPose constructs a viewpoint from azimuth and inclination in degrees.
func NewPose(azimuth, inclination float64) Pose {
	return Pose{custom: true, azimuth: azimuth, inclination: inclination}
}

func (pose Pose) materialize(lib *swiftgo.Library) (*swiftgo.Value, error) {
	if pose.custom {
		typ, err := lib.TypeByAccessor("$s6Charts11Chart3DPoseVMa")
		if err != nil {
			return nil, err
		}
		call, err := lib.Bind(swiftcall.Plan{
			Symbol:         "$s6Charts11Chart3DPoseV7azimuth11inclinationACSo7SPAnglea_AGtcfC",
			IndirectResult: true,
			Args: []swiftcall.ArgSpec{
				{Kind: swiftcall.KindFloat, Reg: 0, Stack: -1, Width: 8, Align: 8},
				{Kind: swiftcall.KindFloat, Reg: 1, Stack: -1, Width: 8, Align: 8},
			},
		})
		if err != nil {
			return nil, err
		}
		// Spatial.Angle2D.degrees inlines this conversion in the compiler
		// probe and passes each native Angle2D as a Double in d0/d1.
		args := []swiftcall.Arg{
			swiftcall.Float64(pose.azimuth / 180 * math.Pi),
			swiftcall.Float64(pose.inclination / 180 * math.Pi),
		}
		return lib.NewValue(typ, func(dst unsafe.Pointer) error {
			_, err := call.Execute(0, uintptr(dst), args)
			return err
		})
	}
	getter := "7defaultACvgZ"
	switch pose.preset {
	case chartPoseFront:
		getter = "5frontACvgZ"
	case chartPoseBack:
		getter = "4backACvgZ"
	case chartPoseTop:
		getter = "3topACvgZ"
	case chartPoseBottom:
		getter = "6bottomACvgZ"
	case chartPoseLeft:
		getter = "4leftACvgZ"
	case chartPoseRight:
		getter = "5rightACvgZ"
	}
	return chartCameraPresetValue(lib, "$s6Charts11Chart3DPoseV", getter)
}

func chartCameraPresetValue(lib *swiftgo.Library, typeSymbol, getter string) (*swiftgo.Value, error) {
	typ, err := lib.TypeByAccessor(typeSymbol + "Ma")
	if err != nil {
		return nil, err
	}
	call, err := lib.Bind(swiftcall.Plan{Symbol: typeSymbol + getter, IndirectResult: true})
	if err != nil {
		return nil, err
	}
	return lib.NewValue(typ, func(dst unsafe.Pointer) error {
		_, err := call.Execute(0, uintptr(dst), nil)
		return err
	})
}

const (
	chart3DProjectionSymbol = "$s7SwiftUI4ViewP6ChartsE23chart3DCameraProjectionyQrAD06Chart3fG0VF"
	chart3DPoseSymbol       = "$s7SwiftUI4ViewP6ChartsE11chart3DPoseyQrAD06Chart3F0VF"
)

func chartCameraModifier(view swiftui.View, symbol string, newOption func(*swiftgo.Library) (*swiftgo.Value, error)) swiftui.View {
	return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if err := requireChart3D("camera modifier"); err != nil {
			return nil, err
		}
		charts := chartsbind.Default()
		if err := charts.Err(); err != nil {
			return nil, err
		}
		lib := charts.SwiftLibrary()
		base, err := erasedChartView(s, lib, view)
		if err != nil {
			return nil, err
		}
		defer base.Close()
		arg, err := newOption(lib)
		if err != nil {
			return nil, err
		}
		defer arg.Close()
		// Compiler IR passes the borrowed option in x0, receiver
		// metadata and witness in x1 and x2, and receiver storage in x20.
		plan := swiftcall.Plan{
			Symbol: symbol, Self: swiftcall.SelfPointer, IndirectResult: true,
			Args: []swiftcall.ArgSpec{
				{Reg: 0, Stack: -1, Width: 8, Align: 8, Ownership: swiftcall.OwnershipBorrow},
			},
			Hidden: []swiftcall.ArgSpec{
				{Reg: 1, Stack: -1, Width: 8, Align: 8},
				{Reg: 2, Stack: -1, Width: 8, Align: 8},
			},
		}
		return callChartViewModifier(s, lib, base, plan, nil, func(invoke func([]swiftcall.Arg) error) error {
			return arg.Borrow(func(p unsafe.Pointer) error {
				return invoke([]swiftcall.Arg{swiftcall.Int(uintptr(p))})
			})
		})
	})
}

func erasedChartView(s *viewcore.Scope, lib *swiftgo.Library, v swiftui.View) (*swiftgo.Value, error) {
	root, err := viewcore.MaterializeView(s, v)
	if err != nil {
		return nil, err
	}
	erased, err := s.Lib().AnyView().New(root)
	if err != nil {
		return nil, err
	}
	defer erased.Close()
	return viewcore.CopySwiftValue(lib, erased.SwiftValue())
}

func callChartViewModifier(s *viewcore.Scope, lib *swiftgo.Library, base *swiftgo.Value, plan swiftcall.Plan, domain []uintptr, args func(func([]swiftcall.Arg) error) error) (swiftuibind.View, error) {
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	vp, err := s.Lib().Protocol("$s7SwiftUI4ViewMp")
	if err != nil {
		return nil, err
	}
	bt := base.Type()
	witness, err := bt.WitnessTable(vp)
	if err != nil {
		return nil, err
	}
	hidden := []uintptr{bt.Pointer(), witness}
	if len(domain) != 0 {
		hidden = []uintptr{bt.Pointer(), domain[0], witness, domain[1]}
	}
	desc, err := lib.Resolve(plan.Symbol + "QOMQ")
	if err != nil {
		return nil, err
	}
	outType, err := rt.OpaqueType(desc, hidden, 0)
	if err != nil {
		return nil, err
	}
	call, err := lib.Bind(plan)
	if err != nil {
		return nil, err
	}
	out, err := lib.NewValue(outType, func(dst unsafe.Pointer) error {
		return args(func(values []swiftcall.Arg) error {
			_, err := call.ExecuteOn(base, uintptr(dst), values, hidden...)
			return err
		})
	})
	if err != nil {
		return nil, fmt.Errorf("charts3d: modifier: %w", err)
	}
	defer out.Close()
	value, err := viewcore.CopySwiftValue(s.SwiftLibrary(), out)
	if err != nil {
		return nil, err
	}
	s.Track(value)
	return viewcore.SwiftValue{Value: value}, nil
}
