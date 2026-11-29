//go:build darwin && arm64

package swiftuibind

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftgo/swiftruntime"
)

// DragGestureType exposes static Swift SwiftUI.DragGesture members on a specific [Library].
type DragGestureType struct {
	lib *Library
}

// DragGesture returns the static namespace for Swift SwiftUI.DragGesture.
func (l *Library) DragGesture() DragGestureType {
	return DragGestureType{lib: l}
}

// SwiftType resolves the Swift runtime type metadata for SwiftUI.DragGesture.
func (t DragGestureType) SwiftType() (swiftruntime.Type, error) {
	if err := t.lib.ready(); err != nil {
		return swiftruntime.Type{}, err
	}
	return t.lib.lib.TypeByAccessor("$s7SwiftUI11DragGestureVMa")
}

// DragGesture holds a live Swift SwiftUI.DragGesture value. Call Close when done to run its destroy witness.
type DragGesture struct {
	lib *Library
	val *swiftgo.Value
}

// Close destroys the underlying Swift SwiftUI.DragGesture value and releases its pinned storage.
func (v *DragGesture) Close() error {
	if v == nil || v.val == nil {
		return nil
	}
	return v.val.Close()
}

// String formats the underlying Swift SwiftUI.DragGesture value via CustomStringConvertible.
func (v *DragGesture) String() string {
	if v == nil || v.val == nil {
		return ""
	}
	return v.val.String()
}

// SwiftValue returns the underlying [*swiftgo.Value] handle, or nil if v is nil.
func (v *DragGesture) SwiftValue() *swiftgo.Value {
	if v == nil {
		return nil
	}
	return v.val
}

// SwiftType returns the Swift runtime type metadata for SwiftUI.DragGesture.
func (v *DragGesture) SwiftType() (swiftruntime.Type, error) {
	if v == nil || v.val == nil {
		return swiftruntime.Type{}, swiftgo.ErrClosed
	}
	return v.val.Type(), nil
}

var planDragGestureMinimumDistance = swiftcall.Plan{
	Symbol: "$s7SwiftUI11DragGestureV15minimumDistance12CoreGraphics7CGFloatVvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat},
}

// MinimumDistance reads Swift property DragGesture.minimumDistance.
func (v *DragGesture) MinimumDistance() float64 {
	if v == nil || v.val == nil {
		return 0
	}
	res, err := v.lib.lib.CallScalar(planDragGestureMinimumDistance, v.val, false)
	if err != nil {
		return 0
	}
	return math.Float64frombits(uint64(res.F[0][0]))
}

var planDragGestureTypeNewMinimumDistanceCoordinateSpace = swiftcall.Plan{
	Symbol:         "$s7SwiftUI11DragGestureV15minimumDistance15coordinateSpaceAC12CoreGraphics7CGFloatV_AA010CoordinateH0OtcfC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindFloat, Width: 8, Align: 8, Reg: 0, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Ownership: swiftcall.OwnershipTake},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

// NewMinimumDistanceCoordinateSpace calls Swift DragGesture.init(minimumDistance:coordinateSpace:).
func (t DragGestureType) NewMinimumDistanceCoordinateSpace(minimumDistance float64, coordinateSpace *CoordinateSpace2) (*DragGesture, error) {
	if err := t.lib.ready(); err != nil {
		return nil, err
	}
	res, err := t.lib.lib.CallIndirectValue(
		planDragGestureTypeNewMinimumDistanceCoordinateSpace,
		"$s7SwiftUI11DragGestureVMa",
		swiftgo.RawArg(swiftcall.Float64(minimumDistance)),
		swiftgo.ValTakePtr(coordinateSpace.SwiftValue()),
	)
	if err != nil {
		return nil, err
	}
	return &DragGesture{lib: t.lib, val: res}, nil
}

// DragGestureValue holds a live Swift SwiftUI.DragGesture.Value value.
type DragGestureValue struct {
	lib *Library
	val *swiftgo.Value
}

// Close destroys the underlying Swift SwiftUI.DragGesture.Value value.
func (v *DragGestureValue) Close() error {
	if v == nil || v.val == nil {
		return nil
	}
	return v.val.Close()
}

// SwiftValue returns the underlying [*swiftgo.Value] handle, or nil if v is nil.
func (v *DragGestureValue) SwiftValue() *swiftgo.Value {
	if v == nil {
		return nil
	}
	return v.val
}

var planDragGestureValueLocation = swiftcall.Plan{
	Symbol: "$s7SwiftUI11DragGestureV5ValueV8locationSo7CGPointVvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat, Count: 2},
}

// Location reads Swift property DragGesture.Value.location.
func (v *DragGestureValue) Location() CGPoint {
	if v == nil || v.val == nil {
		return CGPoint{}
	}
	bp, err := v.lib.bind(planDragGestureValueLocation)
	if err != nil {
		return CGPoint{}
	}
	res, err := bp.ExecuteOn(v.val, 0, nil)
	if err != nil {
		return CGPoint{}
	}
	return CGPoint{X: math.Float64frombits(uint64(res.F[0][0])), Y: math.Float64frombits(uint64(res.F[1][0]))}
}

var planDragGestureValueStartLocation = swiftcall.Plan{
	Symbol: "$s7SwiftUI11DragGestureV5ValueV13startLocationSo7CGPointVvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat, Count: 2},
}

// StartLocation reads Swift property DragGesture.Value.startLocation.
func (v *DragGestureValue) StartLocation() CGPoint {
	if v == nil || v.val == nil {
		return CGPoint{}
	}
	bp, err := v.lib.bind(planDragGestureValueStartLocation)
	if err != nil {
		return CGPoint{}
	}
	res, err := bp.ExecuteOn(v.val, 0, nil)
	if err != nil {
		return CGPoint{}
	}
	return CGPoint{X: math.Float64frombits(uint64(res.F[0][0])), Y: math.Float64frombits(uint64(res.F[1][0]))}
}

var planDragGestureValueTranslation = swiftcall.Plan{
	Symbol: "$s7SwiftUI11DragGestureV5ValueV11translationSo6CGSizeVvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat, Count: 2},
}

// Translation reads Swift property DragGesture.Value.translation.
func (v *DragGestureValue) Translation() CGSize {
	if v == nil || v.val == nil {
		return CGSize{}
	}
	bp, err := v.lib.bind(planDragGestureValueTranslation)
	if err != nil {
		return CGSize{}
	}
	res, err := bp.ExecuteOn(v.val, 0, nil)
	if err != nil {
		return CGSize{}
	}
	return CGSize{Width: math.Float64frombits(uint64(res.F[0][0])), Height: math.Float64frombits(uint64(res.F[1][0]))}
}

var planDragGestureValuePredictedEndLocation = swiftcall.Plan{
	Symbol: "$s7SwiftUI11DragGestureV5ValueV20predictedEndLocationSo7CGPointVvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat, Count: 2},
}

// PredictedEndLocation reads Swift property DragGesture.Value.predictedEndLocation.
func (v *DragGestureValue) PredictedEndLocation() CGPoint {
	if v == nil || v.val == nil {
		return CGPoint{}
	}
	bp, err := v.lib.bind(planDragGestureValuePredictedEndLocation)
	if err != nil {
		return CGPoint{}
	}
	res, err := bp.ExecuteOn(v.val, 0, nil)
	if err != nil {
		return CGPoint{}
	}
	return CGPoint{X: math.Float64frombits(uint64(res.F[0][0])), Y: math.Float64frombits(uint64(res.F[1][0]))}
}

var planDragGestureValuePredictedEndTranslation = swiftcall.Plan{
	Symbol: "$s7SwiftUI11DragGestureV5ValueV23predictedEndTranslationSo6CGSizeVvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat, Count: 2},
}

// PredictedEndTranslation reads Swift property DragGesture.Value.predictedEndTranslation.
func (v *DragGestureValue) PredictedEndTranslation() CGSize {
	if v == nil || v.val == nil {
		return CGSize{}
	}
	bp, err := v.lib.bind(planDragGestureValuePredictedEndTranslation)
	if err != nil {
		return CGSize{}
	}
	res, err := bp.ExecuteOn(v.val, 0, nil)
	if err != nil {
		return CGSize{}
	}
	return CGSize{Width: math.Float64frombits(uint64(res.F[0][0])), Height: math.Float64frombits(uint64(res.F[1][0]))}
}

// MagnifyGestureType exposes static Swift SwiftUI.MagnifyGesture members on a specific [Library].
type MagnifyGestureType struct {
	lib *Library
}

// MagnifyGesture returns the static namespace for Swift SwiftUI.MagnifyGesture.
func (l *Library) MagnifyGesture() MagnifyGestureType {
	return MagnifyGestureType{lib: l}
}

// SwiftType resolves the Swift runtime type metadata for SwiftUI.MagnifyGesture.
func (t MagnifyGestureType) SwiftType() (swiftruntime.Type, error) {
	if err := t.lib.ready(); err != nil {
		return swiftruntime.Type{}, err
	}
	return t.lib.lib.TypeByAccessor("$s7SwiftUI14MagnifyGestureVMa")
}

// MagnifyGesture holds a live Swift SwiftUI.MagnifyGesture value. Call Close when done to run its destroy witness.
type MagnifyGesture struct {
	lib *Library
	val *swiftgo.Value
}

// Close destroys the underlying Swift SwiftUI.MagnifyGesture value and releases its pinned storage.
func (v *MagnifyGesture) Close() error {
	if v == nil || v.val == nil {
		return nil
	}
	return v.val.Close()
}

// String formats the underlying Swift SwiftUI.MagnifyGesture value via CustomStringConvertible.
func (v *MagnifyGesture) String() string {
	if v == nil || v.val == nil {
		return ""
	}
	return v.val.String()
}

// SwiftValue returns the underlying [*swiftgo.Value] handle, or nil if v is nil.
func (v *MagnifyGesture) SwiftValue() *swiftgo.Value {
	if v == nil {
		return nil
	}
	return v.val
}

// SwiftType returns the Swift runtime type metadata for SwiftUI.MagnifyGesture.
func (v *MagnifyGesture) SwiftType() (swiftruntime.Type, error) {
	if v == nil || v.val == nil {
		return swiftruntime.Type{}, swiftgo.ErrClosed
	}
	return v.val.Type(), nil
}

var planMagnifyGestureMinimumScaleDelta = swiftcall.Plan{
	Symbol: "$s7SwiftUI14MagnifyGestureV17minimumScaleDelta12CoreGraphics7CGFloatVvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat},
}

// MinimumScaleDelta reads Swift property MagnifyGesture.minimumScaleDelta.
func (v *MagnifyGesture) MinimumScaleDelta() float64 {
	if v == nil || v.val == nil {
		return 0
	}
	res, err := v.lib.lib.CallScalar(planMagnifyGestureMinimumScaleDelta, v.val, false)
	if err != nil {
		return 0
	}
	return math.Float64frombits(uint64(res.F[0][0]))
}

var planMagnifyGestureTypeNewMinimumScaleDelta = swiftcall.Plan{
	Symbol:         "$s7SwiftUI14MagnifyGestureV17minimumScaleDeltaAC12CoreGraphics7CGFloatV_tcfC",
	IndirectResult: true,
	Args:           []swiftcall.ArgSpec{{Kind: swiftcall.KindFloat, Width: 8, Align: 8, Reg: 0, Stack: -1}},
	Result:         swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

// NewMinimumScaleDelta calls Swift MagnifyGesture.init(minimumScaleDelta:).
func (t MagnifyGestureType) NewMinimumScaleDelta(minimumScaleDelta float64) (*MagnifyGesture, error) {
	if err := t.lib.ready(); err != nil {
		return nil, err
	}
	res, err := t.lib.lib.CallIndirectValue(
		planMagnifyGestureTypeNewMinimumScaleDelta,
		"$s7SwiftUI14MagnifyGestureVMa",
		swiftgo.RawArg(swiftcall.Float64(minimumScaleDelta)),
	)
	if err != nil {
		return nil, err
	}
	return &MagnifyGesture{lib: t.lib, val: res}, nil
}

// New calls Swift MagnifyGesture.init(minimumScaleDelta:) with its default delta (0.01).
func (t MagnifyGestureType) New() (*MagnifyGesture, error) {
	return t.NewMinimumScaleDelta(0.01)
}

// MagnifyGestureValue holds a live Swift SwiftUI.MagnifyGesture.Value value.
type MagnifyGestureValue struct {
	lib *Library
	val *swiftgo.Value
}

// Close destroys the underlying Swift SwiftUI.MagnifyGesture.Value value.
func (v *MagnifyGestureValue) Close() error {
	if v == nil || v.val == nil {
		return nil
	}
	return v.val.Close()
}

// SwiftValue returns the underlying [*swiftgo.Value] handle, or nil if v is nil.
func (v *MagnifyGestureValue) SwiftValue() *swiftgo.Value {
	if v == nil {
		return nil
	}
	return v.val
}

var planMagnifyGestureValueMagnification = swiftcall.Plan{
	Symbol: "$s7SwiftUI14MagnifyGestureV5ValueV13magnification12CoreGraphics7CGFloatVvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat},
}

// Magnification reads Swift property MagnifyGesture.Value.magnification.
func (v *MagnifyGestureValue) Magnification() float64 {
	if v == nil || v.val == nil {
		return 0
	}
	res, err := v.lib.lib.CallScalar(planMagnifyGestureValueMagnification, v.val, false)
	if err != nil {
		return 0
	}
	return math.Float64frombits(uint64(res.F[0][0]))
}

var planMagnifyGestureValueVelocity = swiftcall.Plan{
	Symbol: "$s7SwiftUI14MagnifyGestureV5ValueV8velocity12CoreGraphics7CGFloatVvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat},
}

// Velocity reads Swift property MagnifyGesture.Value.velocity.
func (v *MagnifyGestureValue) Velocity() float64 {
	if v == nil || v.val == nil {
		return 0
	}
	res, err := v.lib.lib.CallScalar(planMagnifyGestureValueVelocity, v.val, false)
	if err != nil {
		return 0
	}
	return math.Float64frombits(uint64(res.F[0][0]))
}

var planMagnifyGestureValueStartAnchor = swiftcall.Plan{
	Symbol: "$s7SwiftUI14MagnifyGestureV5ValueV11startAnchorAA9UnitPointVvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat, Count: 2},
}

// StartAnchor reads Swift property MagnifyGesture.Value.startAnchor.
func (v *MagnifyGestureValue) StartAnchor() UnitPoint {
	if v == nil || v.val == nil {
		return UnitPoint{}
	}
	bp, err := v.lib.bind(planMagnifyGestureValueStartAnchor)
	if err != nil {
		return UnitPoint{}
	}
	res, err := bp.ExecuteOn(v.val, 0, nil)
	if err != nil {
		return UnitPoint{}
	}
	return UnitPoint{X: math.Float64frombits(uint64(res.F[0][0])), Y: math.Float64frombits(uint64(res.F[1][0]))}
}

var planMagnifyGestureValueStartLocation = swiftcall.Plan{
	Symbol: "$s7SwiftUI14MagnifyGestureV5ValueV13startLocationSo7CGPointVvg",
	Self:   swiftcall.SelfPointer,
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultFloat, Count: 2},
}

// StartLocation reads Swift property MagnifyGesture.Value.startLocation.
func (v *MagnifyGestureValue) StartLocation() CGPoint {
	if v == nil || v.val == nil {
		return CGPoint{}
	}
	bp, err := v.lib.bind(planMagnifyGestureValueStartLocation)
	if err != nil {
		return CGPoint{}
	}
	res, err := bp.ExecuteOn(v.val, 0, nil)
	if err != nil {
		return CGPoint{}
	}
	return CGPoint{X: math.Float64frombits(uint64(res.F[0][0])), Y: math.Float64frombits(uint64(res.F[1][0]))}
}

// GestureWrapper holds a live Swift gesture modifier result (such as
// _ChangedGesture<G> or _EndedGesture<G>) and satisfies [Gesture].
type GestureWrapper struct {
	lib *Library
	val *swiftgo.Value
}

// Close destroys the underlying Swift gesture value.
func (v *GestureWrapper) Close() error {
	if v == nil || v.val == nil {
		return nil
	}
	return v.val.Close()
}

// String formats the underlying Swift gesture value.
func (v *GestureWrapper) String() string {
	if v == nil || v.val == nil {
		return ""
	}
	return v.val.String()
}

// SwiftValue returns the underlying [*swiftgo.Value] handle, or nil if v is nil.
func (v *GestureWrapper) SwiftValue() *swiftgo.Value {
	if v == nil {
		return nil
	}
	return v.val
}

// SwiftType returns the Swift runtime type metadata for this gesture wrapper.
func (v *GestureWrapper) SwiftType() (swiftruntime.Type, error) {
	if v == nil || v.val == nil {
		return swiftruntime.Type{}, swiftgo.ErrClosed
	}
	return v.val.Type(), nil
}

var planGestureOnEnded = swiftcall.Plan{
	Symbol:         "$s7SwiftUI7GesturePAAE7onEndedyAA01_eC0VyxGy5ValueQzcF",
	Self:           swiftcall.SelfPointer,
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 2, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 3, Stack: -1},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

var planGestureOnChanged = swiftcall.Plan{
	Symbol:         "$s7SwiftUI7GesturePAASQ5ValueRpzrlE9onChangedyAA01_fC0VyxGyAEcF",
	Self:           swiftcall.SelfPointer,
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1, Count: 2, Ownership: swiftcall.OwnershipBorrow},
	},
	Hidden: []swiftcall.ArgSpec{
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 2, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 3, Stack: -1},
		{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 4, Stack: -1},
	},
	Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
}

func (l *Library) gestureOnChanged(
	self *swiftgo.Value,
	valueAccessor string,
	retMangled string,
	dispatch func(*swiftgo.Value),
) (*GestureWrapper, error) {
	if self == nil {
		return nil, swiftgo.ErrClosed
	}
	if dispatch == nil {
		return nil, fmt.Errorf("swiftuibind: nil gesture callback")
	}
	bp, err := l.bind(planGestureOnChanged)
	if err != nil {
		return nil, err
	}
	valType, err := l.lib.TypeByAccessor(valueAccessor)
	if err != nil {
		return nil, err
	}
	called := false
	carg0, err := swiftclosure.LendEscapingFrameFunc(func(frame *swiftclosure.Frame) error {
		if frame.X[0] == 0 {
			return fmt.Errorf("swiftuibind: nil Swift callback argument")
		}
		src := *(*unsafe.Pointer)(unsafe.Pointer(&frame.X[0]))
		argVal, err := l.lib.NewValue(valType, func(dst unsafe.Pointer) error {
			return valType.Copy(dst, src)
		})
		if err != nil {
			return err
		}
		defer argVal.Close()
		dispatch(argVal)
		return nil
	}, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if called {
			carg0.Detach()
		} else {
			carg0.Close()
		}
	}()
	args := []swiftcall.Arg{
		{Lo: carg0.Function(), Hi: carg0.Context(), Kind: swiftcall.KindInt},
	}
	genWT0, err := l.witnessTable(self.Type(), "$s7SwiftUI7GestureMp")
	if err != nil {
		return nil, err
	}
	genWT1, err := l.witnessTable(valType, "$sSQMp")
	if err != nil {
		return nil, err
	}
	hidden := []uintptr{self.Type().Pointer(), genWT0, genWT1}
	retType, err := l.lib.TypeByMangledName(retMangled)
	if err != nil {
		return nil, err
	}
	retVal, err := l.lib.NewValue(retType, func(dst unsafe.Pointer) error {
		called = true
		_, callErr := bp.ExecuteOn(self, uintptr(dst), args, hidden...)
		return callErr
	})
	if err != nil {
		return nil, err
	}
	return &GestureWrapper{lib: l, val: retVal}, nil
}

func (l *Library) gestureOnEnded(
	self *swiftgo.Value,
	valueAccessor string,
	retMangled string,
	dispatch func(*swiftgo.Value),
) (*GestureWrapper, error) {
	if self == nil {
		return nil, swiftgo.ErrClosed
	}
	if dispatch == nil {
		return nil, fmt.Errorf("swiftuibind: nil gesture callback")
	}
	bp, err := l.bind(planGestureOnEnded)
	if err != nil {
		return nil, err
	}
	valType, err := l.lib.TypeByAccessor(valueAccessor)
	if err != nil {
		return nil, err
	}
	called := false
	carg0, err := swiftclosure.LendEscapingFrameFunc(func(frame *swiftclosure.Frame) error {
		if frame.X[0] == 0 {
			return fmt.Errorf("swiftuibind: nil Swift callback argument")
		}
		src := *(*unsafe.Pointer)(unsafe.Pointer(&frame.X[0]))
		argVal, err := l.lib.NewValue(valType, func(dst unsafe.Pointer) error {
			return valType.Copy(dst, src)
		})
		if err != nil {
			return err
		}
		defer argVal.Close()
		dispatch(argVal)
		return nil
	}, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if called {
			carg0.Detach()
		} else {
			carg0.Close()
		}
	}()
	args := []swiftcall.Arg{
		{Lo: carg0.Function(), Hi: carg0.Context(), Kind: swiftcall.KindInt},
	}
	genWT0, err := l.witnessTable(self.Type(), "$s7SwiftUI7GestureMp")
	if err != nil {
		return nil, err
	}
	hidden := []uintptr{self.Type().Pointer(), genWT0}
	retType, err := l.lib.TypeByMangledName(retMangled)
	if err != nil {
		return nil, err
	}
	retVal, err := l.lib.NewValue(retType, func(dst unsafe.Pointer) error {
		called = true
		_, callErr := bp.ExecuteOn(self, uintptr(dst), args, hidden...)
		return callErr
	})
	if err != nil {
		return nil, err
	}
	return &GestureWrapper{lib: l, val: retVal}, nil
}

// OnChanged calls Swift method DragGesture.onChanged(_:).
func (v *DragGesture) OnChanged(action func(*DragGestureValue)) (*GestureWrapper, error) {
	if v == nil || v.val == nil {
		return nil, swiftgo.ErrClosed
	}
	if action == nil {
		return nil, fmt.Errorf("swiftuibind: nil DragGesture.OnChanged callback")
	}
	return v.lib.gestureOnChanged(
		v.val,
		"$s7SwiftUI11DragGestureV5ValueVMa",
		"7SwiftUI15_ChangedGestureVyAA04DragD0VG",
		func(val *swiftgo.Value) { action(&DragGestureValue{lib: v.lib, val: val}) },
	)
}

// OnEnded calls Swift method DragGesture.onEnded(_:).
func (v *DragGesture) OnEnded(action func(*DragGestureValue)) (*GestureWrapper, error) {
	if v == nil || v.val == nil {
		return nil, swiftgo.ErrClosed
	}
	if action == nil {
		return nil, fmt.Errorf("swiftuibind: nil DragGesture.OnEnded callback")
	}
	return v.lib.gestureOnEnded(
		v.val,
		"$s7SwiftUI11DragGestureV5ValueVMa",
		"7SwiftUI13_EndedGestureVyAA04DragD0VG",
		func(val *swiftgo.Value) { action(&DragGestureValue{lib: v.lib, val: val}) },
	)
}

// OnEndedDrag calls Swift method _ChangedGesture<DragGesture>.onEnded(_:),
// allowing callers to attach both OnChanged and OnEnded to a DragGesture.
func (v *GestureWrapper) OnEndedDrag(action func(*DragGestureValue)) (*GestureWrapper, error) {
	if v == nil || v.val == nil {
		return nil, swiftgo.ErrClosed
	}
	if action == nil {
		return nil, fmt.Errorf("swiftuibind: nil DragGesture.OnEnded callback")
	}
	return v.lib.gestureOnEnded(
		v.val,
		"$s7SwiftUI11DragGestureV5ValueVMa",
		"7SwiftUI13_EndedGestureVyAA08_ChangedD0VyAA04DragD0VGG",
		func(val *swiftgo.Value) { action(&DragGestureValue{lib: v.lib, val: val}) },
	)
}

// OnChanged calls Swift method MagnifyGesture.onChanged(_:).
func (v *MagnifyGesture) OnChanged(action func(*MagnifyGestureValue)) (*GestureWrapper, error) {
	if v == nil || v.val == nil {
		return nil, swiftgo.ErrClosed
	}
	if action == nil {
		return nil, fmt.Errorf("swiftuibind: nil MagnifyGesture.OnChanged callback")
	}
	return v.lib.gestureOnChanged(
		v.val,
		"$s7SwiftUI14MagnifyGestureV5ValueVMa",
		"7SwiftUI15_ChangedGestureVyAA07MagnifyD0VG",
		func(val *swiftgo.Value) { action(&MagnifyGestureValue{lib: v.lib, val: val}) },
	)
}

// OnEnded calls Swift method MagnifyGesture.onEnded(_:).
func (v *MagnifyGesture) OnEnded(action func(*MagnifyGestureValue)) (*GestureWrapper, error) {
	if v == nil || v.val == nil {
		return nil, swiftgo.ErrClosed
	}
	if action == nil {
		return nil, fmt.Errorf("swiftuibind: nil MagnifyGesture.OnEnded callback")
	}
	return v.lib.gestureOnEnded(
		v.val,
		"$s7SwiftUI14MagnifyGestureV5ValueVMa",
		"7SwiftUI13_EndedGestureVyAA07MagnifyD0VG",
		func(val *swiftgo.Value) { action(&MagnifyGestureValue{lib: v.lib, val: val}) },
	)
}

// OnEndedMagnify calls Swift method _ChangedGesture<MagnifyGesture>.onEnded(_:),
// allowing callers to attach both OnChanged and OnEnded to a MagnifyGesture.
func (v *GestureWrapper) OnEndedMagnify(action func(*MagnifyGestureValue)) (*GestureWrapper, error) {
	if v == nil || v.val == nil {
		return nil, swiftgo.ErrClosed
	}
	if action == nil {
		return nil, fmt.Errorf("swiftuibind: nil MagnifyGesture.OnEnded callback")
	}
	return v.lib.gestureOnEnded(
		v.val,
		"$s7SwiftUI14MagnifyGestureV5ValueVMa",
		"7SwiftUI13_EndedGestureVyAA08_ChangedD0VyAA07MagnifyD0VGG",
		func(val *swiftgo.Value) { action(&MagnifyGestureValue{lib: v.lib, val: val}) },
	)
}
