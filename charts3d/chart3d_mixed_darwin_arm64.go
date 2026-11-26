//go:build darwin && arm64

package charts3d

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftgo/swiftkeypath"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// Surface adds a function surface to a mixed three-dimensional chart.
// Charts may evaluate the function concurrently during drawing.
type Surface struct {
	XLabel, YLabel, ZLabel string
	Function               func(x, z float64) float64
}

// MixedChart builds a native Charts3D chart with the supplied marks in order
// and an optional surface. The mark slice and surface description are copied.
func MixedChart(marks []Mark, surface *Surface) Chart3DView {
	marks = append([]Mark(nil), marks...)
	var plot Surface
	hasSurface := surface != nil
	if hasSurface {
		plot = *surface
	}
	return Chart3DView{chart3D(func(s *viewcore.Scope, c *chartsbind.Library) (viewcore.SwiftValue, error) {
		abi, err := mixedChart3DABI()
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		if hasSurface && plot.Function == nil {
			return viewcore.SwiftValue{}, fmt.Errorf("surface requires a function")
		}
		// Validate the marks before handing a nonthrowing callback to Swift.
		// The callback can then evaluate rows independently and needs no
		// captures holding pinned native values past this render scope.
		for _, mark := range marks {
			probe := viewcore.NewScope(s.Lib())
			raw, err := mark.materialize(probe, c)
			if err == nil {
				_ = raw.Close()
			}
			_ = probe.Close()
			if err != nil {
				return viewcore.SwiftValue{}, err
			}
		}
		uiLib := s.Lib()
		value, err := abi.newRows(len(marks), func(dst unsafe.Pointer, i int) error {
			scope := viewcore.NewScope(uiLib)
			defer scope.Close()
			mark := marks[i]
			var branch int
			switch mark.kind {
			case rectangleMark3D:
				branch = 1
			case ruleMark3D:
				branch = 2
			}
			raw, err := mark.materialize(scope, c)
			if err != nil {
				return err
			}
			scope.Track(raw.Value)
			row, err := mark.style(scope, c, raw)
			if err != nil {
				return err
			}
			defer row.Close()
			pair := abi.left
			if branch >= 2 {
				pair = abi.right
			}
			inner, err := abi.makeConditional(pair, uint32(branch%2), row.Value)
			if err != nil {
				return err
			}
			defer inner.Close()
			outer, err := abi.makeConditional(abi.outer, uint32(branch/2), inner)
			if err != nil {
				return err
			}
			defer outer.Close()
			optional, err := abi.lib.WrapOptionalValue(abi.outer.value, outer)
			if err != nil {
				return err
			}
			defer optional.Destroy()
			return abi.content.Copy(dst, optional.Pointer())
		})
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		if !hasSurface {
			return viewcore.SwiftValue{Value: value}, nil
		}
		defer value.Close()
		surf, err := materializeSurface3D(s, c, plot.XLabel, plot.YLabel, plot.ZLabel, plot.Function)
		if err != nil {
			return viewcore.SwiftValue{}, err
		}
		defer surf.Close()
		tuple, err := abi.takeTuple(value, surf.Value)
		return viewcore.SwiftValue{Value: tuple}, err
	})}
}

type chart3DConditional struct {
	storage, value swiftruntime.Type
	payloads       [2]swiftruntime.Type
}

type chart3DRowsABI struct {
	lib                        *swiftgo.Library
	rt                         *swiftruntime.Runtime
	bound                      *swiftgo.BoundPlan
	index, data, content, rows swiftruntime.Type
	path                       *swiftkeypath.Path
	left, right, outer         chart3DConditional
	bounds                     [2]uintptr
	hidden                     [5]uintptr
}

var mixedChart3DABI = sync.OnceValues(func() (*chart3DRowsABI, error) {
	c := chartsbind.Default()
	if err := c.Err(); err != nil {
		return nil, err
	}
	a := &chart3DRowsABI{lib: c.SwiftLibrary()}
	var err error
	a.rt, err = a.lib.Runtime()
	if err != nil {
		return nil, err
	}
	a.index, err = a.lib.TypeByMangledName("Si")
	if err != nil {
		return nil, err
	}
	a.data, err = a.lib.TypeByMangledName("SnySiG")
	if err != nil {
		return nil, err
	}
	fields, err := a.data.FieldOffsets()
	if err != nil {
		return nil, err
	}
	if len(fields) != len(a.bounds) {
		return nil, fmt.Errorf("Range<Int> has %d fields, want two", len(fields))
	}
	copy(a.bounds[:], fields)

	contentProto, err := c.Chart3DContentProtocol()
	if err != nil {
		return nil, err
	}
	styleProto, err := c.Protocol("$s7SwiftUI10ShapeStyleMp")
	if err != nil {
		return nil, err
	}
	color, err := a.lib.TypeByMangledName("7SwiftUI5ColorV")
	if err != nil {
		return nil, err
	}
	colorWitness, err := color.WitnessTable(styleProto)
	if err != nil {
		return nil, err
	}
	opaque, err := a.lib.Resolve(mark3DColorPlan.Symbol + "QOMQ")
	if err != nil {
		return nil, err
	}
	var leaves [4]swiftruntime.Type
	for i, symbol := range []string{"$s6Charts9PointMarkVMa", "$s6Charts13RectangleMarkVMa", "$s6Charts8RuleMarkVMa"} {
		mark, err := a.lib.TypeByAccessor(symbol)
		if err != nil {
			return nil, err
		}
		witness, err := mark.WitnessTable(contentProto)
		if err != nil {
			return nil, err
		}
		leaves[i], err = a.rt.OpaqueType(opaque, []uintptr{mark.Pointer(), color.Pointer(), witness, colorWitness}, 0)
		if err != nil {
			return nil, err
		}
	}
	leaves[3], err = a.lib.TypeByAccessor("$s6Charts12BuilderEmptyVMa")
	if err != nil {
		return nil, err
	}
	a.left, err = a.conditional(leaves[0], leaves[1])
	if err != nil {
		return nil, err
	}
	a.right, err = a.conditional(leaves[2], leaves[3])
	if err != nil {
		return nil, err
	}
	a.outer, err = a.conditional(a.left.value, a.right.value)
	if err != nil {
		return nil, err
	}
	a.content, err = a.rt.OptionalType(a.outer.value)
	if err != nil {
		return nil, err
	}

	a.hidden[0], a.hidden[1] = a.data.Pointer(), a.content.Pointer()
	for i, witness := range []struct {
		typ    swiftruntime.Type
		symbol string
	}{
		{a.data, "$sSkMp"}, {a.index, "$sSHMp"}, {a.content, "$s6Charts14Chart3DContentMp"},
	} {
		proto, err := c.Protocol(witness.symbol)
		if err != nil {
			return nil, err
		}
		a.hidden[i+2], err = witness.typ.WitnessTable(proto)
		if err != nil {
			return nil, err
		}
	}
	accessor, err := a.lib.Resolve("$s7SwiftUI7ForEachVMa")
	if err != nil {
		return nil, err
	}
	a.rows, err = a.rt.InstantiateGeneric(accessor, a.data.Pointer(), a.index.Pointer(), a.content.Pointer(), a.hidden[2], a.hidden[3])
	if err != nil {
		return nil, err
	}
	a.bound, err = a.lib.Bind(chart3DRowsPlan)
	if err != nil {
		return nil, err
	}
	keypaths, err := swiftkeypath.New(a.rt)
	if err != nil {
		return nil, err
	}
	a.path, err = keypaths.Identity(a.index)
	if err != nil {
		return nil, err
	}
	return a, nil
})

// A frozen BuilderConditional stores one two-payload enum. Using the live
// enum witnesses keeps tag handling and payload ownership with Swift.
func (a *chart3DRowsABI) conditional(first, second swiftruntime.Type) (chart3DConditional, error) {
	out := chart3DConditional{payloads: [2]swiftruntime.Type{first, second}}
	const base = "$s6Charts18BuilderConditionalV"
	as, err := a.lib.Resolve(base + "7StorageOMa")
	if err != nil {
		return out, err
	}
	out.storage, err = a.rt.InstantiateGeneric(as, first.Pointer(), second.Pointer())
	if err != nil {
		return out, err
	}
	av, err := a.lib.Resolve(base + "Ma")
	if err != nil {
		return out, err
	}
	out.value, err = a.rt.InstantiateGeneric(av, first.Pointer(), second.Pointer())
	if err != nil {
		return out, err
	}
	fields, err := out.value.FieldOffsets()
	if err != nil {
		return out, err
	}
	if len(fields) != 1 || fields[0] != 0 || out.value.Layout() != out.storage.Layout() || !out.storage.HasEnumWitnesses() {
		return out, fmt.Errorf("charts3d: unexpected Charts BuilderConditional storage layout")
	}
	return out, nil
}

func (a *chart3DRowsABI) makeConditional(c chart3DConditional, branch uint32, payload *swiftgo.Value) (*swiftgo.Value, error) {
	t := c.payloads[branch]
	if t.Pointer() != payload.Type().Pointer() {
		return nil, fmt.Errorf("charts3d: unexpected Chart3D branch metadata")
	}
	return a.lib.NewValue(c.value, func(dst unsafe.Pointer) error {
		return payload.Borrow(func(src unsafe.Pointer) error {
			if err := t.Copy(dst, src); err != nil {
				return err
			}
			if err := c.storage.InjectEnumTag(dst, branch); err != nil {
				_ = t.Destroy(dst)
				return err
			}
			return nil
		})
	})
}

func (a *chart3DRowsABI) newRows(n int, write func(unsafe.Pointer, int) error) (*swiftgo.Value, error) {
	data, err := a.lib.NewValue(a.data, func(p unsafe.Pointer) error {
		*(*int)(unsafe.Add(p, a.bounds[0])) = 0
		*(*int)(unsafe.Add(p, a.bounds[1])) = n
		return nil
	})
	if err != nil {
		return nil, err
	}
	defer data.Close()
	ptr, err := data.Pointer()
	if err != nil {
		return nil, err
	}

	loan, err := swiftclosure.LendEscapingValueFunc(a.index, a.content, swiftclosure.Borrow,
		func(dst unsafe.Pointer) error { return a.outer.value.StoreSinglePayloadTag(dst, 1, 1) },
		func(dst, src unsafe.Pointer) error {
			i := *(*int)(src)
			if i < 0 || i >= n {
				return fmt.Errorf("invalid Chart3D row index %d", i)
			}
			return write(dst, i)
		})
	if err != nil {
		return nil, err
	}
	defer loan.Close()
	result, err := a.lib.NewValue(a.rows, func(dst unsafe.Pointer) error {
		if err := a.path.Retain(); err != nil {
			return err
		}
		box := loan.RetainContext()
		args := []swiftcall.Arg{
			swiftcall.Int(uintptr(ptr)),
			swiftcall.Int(a.path.Object()),
			{Kind: swiftcall.KindInt, Lo: loan.Function(), Hi: box},
		}
		_, err := a.bound.Execute(0, uintptr(dst), args, a.hidden[:]...)
		runtime.KeepAlive(data)
		if err != nil {
			a.rt.Release(a.path.Object())
			a.rt.Release(box)
			return err
		}
		data.Discard()
		loan.Detach()
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := loan.Err(); err != nil {
		_ = result.Close()
		return nil, err
	}
	return result, nil
}

// Swift's two-element result builder calls the native BuilderTuple
// initializer with a pointer pack, its length, and a metadata pack.
func (a *chart3DRowsABI) takeTuple(first, second *swiftgo.Value) (*swiftgo.Value, error) {
	metadata := [2]uintptr{first.Type().Pointer(), second.Type().Pointer()}
	accessor, err := a.lib.Resolve("$s6Charts12BuilderTupleVMa")
	if err != nil {
		return nil, err
	}
	var pin runtime.Pinner
	pin.Pin(&metadata)
	defer pin.Unpin()
	typ, err := a.rt.InstantiateGeneric(accessor, 2, uintptr(unsafe.Pointer(&metadata[0])))
	if err != nil {
		return nil, err
	}
	call, err := a.lib.Bind(chart3DTuplePlan)
	if err != nil {
		return nil, err
	}
	return a.lib.NewValue(typ, func(dst unsafe.Pointer) error {
		err := first.Borrow(func(a unsafe.Pointer) error {
			return second.Borrow(func(b unsafe.Pointer) error {
				elements := [2]uintptr{uintptr(a), uintptr(b)}
				pin.Pin(&elements)
				_, err := call.Execute(0, uintptr(dst), []swiftcall.Arg{
					swiftcall.Int(uintptr(unsafe.Pointer(&elements[0]))),
				}, 2, uintptr(unsafe.Pointer(&metadata[0])))
				return err
			})
		})
		if err == nil {
			first.Discard()
			second.Discard()
		}
		return err
	})
}

var chart3DTuplePlan = swiftcall.Plan{
	Symbol:         "$s6Charts12BuilderTupleV8elementsACyxxQp_QPGxxQp_t_tcfC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Reg: 0, Stack: -1, Width: 8, Align: 8, Ownership: swiftcall.OwnershipTake},
	},
	Hidden: []swiftcall.ArgSpec{
		{Reg: 1, Stack: -1, Width: 8, Align: 8},
		{Reg: 2, Stack: -1, Width: 8, Align: 8},
	},
}

// The native ForEach initializer takes Range, KeyPath and the thick
// closure. The Chart3DContent witness occupies the first stack slot.
var chart3DRowsPlan = swiftcall.Plan{
	Symbol:         "$s7SwiftUI7ForEachV6ChartsAD14Chart3DContentR0_rlE_2id7contentACyxq_q0_Gx_s7KeyPathCy7ElementQzq_Gq0_ALctcfC",
	IndirectResult: true,
	Args: []swiftcall.ArgSpec{
		{Reg: 0, Stack: -1, Width: 8, Align: 8, Ownership: swiftcall.OwnershipTake},
		{Reg: 1, Stack: -1, Width: 8, Align: 8, Ownership: swiftcall.OwnershipTake},
		{Reg: 2, Stack: -1, Width: 8, Align: 8, Count: 2, Ownership: swiftcall.OwnershipTake},
	},
	Hidden: []swiftcall.ArgSpec{
		{Reg: 4, Stack: -1, Width: 8, Align: 8},
		{Reg: 5, Stack: -1, Width: 8, Align: 8},
		{Reg: 6, Stack: -1, Width: 8, Align: 8},
		{Reg: 7, Stack: -1, Width: 8, Align: 8},
		{Reg: -1, Stack: 0, Width: 8, Align: 8},
	},
}
