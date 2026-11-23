//go:build darwin && arm64

package pure

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftui/pure/internal/chartsbind"
	swiftui "github.com/tmc/swiftui/pure/internal/swiftuibind"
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

// Chart3DPose describes the viewpoint of a three-dimensional chart.
type Chart3DPose struct {
	preset               cameraPosePreset
	custom               bool
	azimuth, inclination float64
}

var (
	Chart3DPoseDefault = Chart3DPose{preset: chartPoseDefault}
	Chart3DPoseFront   = Chart3DPose{preset: chartPoseFront}
	Chart3DPoseBack    = Chart3DPose{preset: chartPoseBack}
	Chart3DPoseTop     = Chart3DPose{preset: chartPoseTop}
	Chart3DPoseBottom  = Chart3DPose{preset: chartPoseBottom}
	Chart3DPoseLeft    = Chart3DPose{preset: chartPoseLeft}
	Chart3DPoseRight   = Chart3DPose{preset: chartPoseRight}
)

// Chart3DCameraProjection applies the native chart projection modifier.
// An unknown projection uses Apple's automatic projection.
func (v View) Chart3DCameraProjection(projection CameraProjection) View {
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

// Chart3DPose applies the native chart viewpoint modifier.
func (v View) Chart3DPose(pose Chart3DPose) View {
	return chartCameraModifier(v, chart3DPoseSymbol, pose.materialize)
}

// NewChart3DPose constructs a viewpoint from azimuth and inclination in degrees.
func NewChart3DPose(azimuth, inclination float64) Chart3DPose {
	return Chart3DPose{custom: true, azimuth: azimuth, inclination: inclination}
}

func (pose Chart3DPose) materialize(lib *swiftgo.Library) (*swiftgo.Value, error) {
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

func chartCameraModifier(view View, symbol string, newOption func(*swiftgo.Library) (*swiftgo.Value, error)) View {
	return View{build: func(s *Scope) (swiftui.View, error) {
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
	}}
}

func erasedChartView(s *Scope, lib *swiftgo.Library, v View) (*swiftgo.Value, error) {
	root, err := v.Materialize(s)
	if err != nil {
		return nil, err
	}
	erased, err := s.lib.AnyView().New(root)
	if err != nil {
		return nil, err
	}
	defer erased.Close()
	return copyChartValue(lib, erased.SwiftValue())
}

func callChartViewModifier(s *Scope, lib *swiftgo.Library, base *swiftgo.Value, plan swiftcall.Plan, domain []uintptr, args func(func([]swiftcall.Arg) error) error) (swiftui.View, error) {
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	vp, err := s.lib.Protocol("$s7SwiftUI4ViewMp")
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
		return nil, fmt.Errorf("ui: Chart3D modifier: %w", err)
	}
	defer out.Close()
	value, err := copyChartValue(s.lib.SwiftLibrary(), out)
	if err != nil {
		return nil, err
	}
	s.Track(value)
	return swiftValue{value}, nil
}
