//go:build darwin && arm64

package charts

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"math"
	"runtime"
	"sync"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftgo/swiftkeypath"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

//go:embed chart_mixed_plan.gen.json
var mixedChartPlan []byte

// ChartPoint is an integer-domain data point in a line chart.
type ChartPoint struct {
	X int
	Y float64
}

// LinePointChart returns a Swift Charts line with a point mark at each
// supplied coordinate. Data is copied when the view description is created.
func LinePointChart(xLabel, yLabel string, points []ChartPoint) ChartView {
	points = append([]ChartPoint(nil), points...)
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if len(points) == 0 {
			return viewcore.MaterializeView(s, swiftui.Empty())
		}
		c := chartsbind.Default()
		if err := c.Err(); err != nil {
			return nil, fmt.Errorf("swiftui: open Charts: %w", err)
		}
		marks := make([]chartsbind.ChartContent, 0, 2*len(points))
		for _, point := range points {
			if math.IsNaN(point.Y) || math.IsInf(point.Y, 0) {
				return nil, fmt.Errorf("swiftui: line chart: coordinates must be finite")
			}
			x, err := chartCoordinate(s, c, xLabel, point.X)
			if err != nil {
				return nil, fmt.Errorf("swiftui: line chart x: %w", err)
			}
			y, err := chartCoordinate(s, c, yLabel, point.Y)
			if err != nil {
				return nil, fmt.Errorf("swiftui: line chart y: %w", err)
			}
			line, err := c.LineMark().NewXY(x, y)
			if err != nil {
				return nil, fmt.Errorf("swiftui: line chart mark: %w", err)
			}
			s.Track(line)
			dot, err := c.PointMark().NewXY(x, y)
			if err != nil {
				return nil, fmt.Errorf("swiftui: line chart point: %w", err)
			}
			s.Track(dot)
			marks = append(marks, line, dot)
		}
		return renderChartMarks(s, c, marks)
	})}
}

func renderChartMarks(s *viewcore.Scope, c *chartsbind.Library, marks []chartsbind.ChartContent) (swiftuibind.View, error) {
	if len(marks) == 0 {
		return viewcore.MaterializeView(s, swiftui.Empty())
	}
	erased := make([]*chartsbind.AnyChartContent, 0, len(marks))
	handoff := false
	defer func() {
		if !handoff {
			for _, mark := range erased {
				_ = mark.Close()
			}
		}
	}()
	for _, mark := range marks {
		v := c.AnyChartContent().New(mark)
		if v == nil {
			return nil, fmt.Errorf("swiftui: erase chart mark: %w", errors.Join(c.Err(), swiftgo.ErrClosed))
		}
		erased = append(erased, v)
	}
	abi, err := mixedChartABI()
	if err != nil {
		return nil, fmt.Errorf("swiftui: chart ABI: %w", err)
	}
	items, err := abi.newRows(erased)
	if err != nil {
		return nil, fmt.Errorf("swiftui: chart rows: %w", err)
	}
	// Swift owns the enclosing callback and its mark captures from here.
	handoff = true
	s.Track(items)
	chart, err := c.Chart().NewContent(chartsbind.ValueBuilder[viewcore.SwiftValue]{Fallback: viewcore.SwiftValue{Value: items}})
	if err != nil {
		return nil, fmt.Errorf("swiftui: create chart: %w", err)
	}
	s.Track(chart)
	out, err := viewcore.CopySwiftValue(s.SwiftLibrary(), chart.SwiftValue())
	if err != nil {
		return nil, fmt.Errorf("swiftui: chart view: %w", err)
	}
	s.Track(out)
	return viewcore.SwiftValue{Value: out}, nil
}

type chartRowsABI struct {
	lib                        *swiftgo.Library
	rt                         *swiftruntime.Runtime
	bound                      *swiftgo.BoundPlan
	index, data, content, rows swiftruntime.Type
	path                       *swiftkeypath.Path
	bounds                     [2]uintptr
	hidden                     [5]uintptr
}

// The Charts library and its identity key path remain live for the duration
// of the process. All an individual Swift ForEach receives is its own retain.
var mixedChartABI = sync.OnceValues(func() (*chartRowsABI, error) {
	c := chartsbind.Default()
	a := &chartRowsABI{lib: c.SwiftLibrary()}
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
	a.content, err = c.AnyChartContent().SwiftType()
	if err != nil {
		return nil, err
	}
	a.rows, err = a.lib.TypeByMangledName("7SwiftUI7ForEachVySnySiGSi6Charts15AnyChartContentVG")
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
	var plan swiftcall.Plan
	if err := json.Unmarshal(mixedChartPlan, &plan); err != nil {
		return nil, err
	}
	a.bound, err = a.lib.Bind(plan)
	if err != nil {
		return nil, err
	}
	a.hidden[0], a.hidden[1] = a.data.Pointer(), a.content.Pointer()
	for i, witness := range []struct {
		typ    swiftruntime.Type
		symbol string
	}{
		{a.data, "$sSkMp"}, {a.index, "$sSHMp"}, {a.content, "$s6Charts12ChartContentMp"},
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

func (a *chartRowsABI) newRows(marks []*chartsbind.AnyChartContent) (*swiftgo.Value, error) {
	data, err := a.lib.NewValue(a.data, func(p unsafe.Pointer) error {
		*(*int)(unsafe.Add(p, a.bounds[0])) = 0
		*(*int)(unsafe.Add(p, a.bounds[1])) = len(marks)
		return nil
	})
	if err != nil {
		return nil, err
	}
	defer data.Close()
	p, err := data.Pointer()
	if err != nil {
		return nil, err
	}

	write := func(dst unsafe.Pointer, i int) error {
		return marks[i].SwiftValue().Borrow(func(src unsafe.Pointer) error {
			return a.content.Copy(dst, src)
		})
	}
	loan, err := swiftclosure.LendEscapingValueFunc(a.index, a.content, swiftclosure.Borrow,
		func(dst unsafe.Pointer) error { return write(dst, 0) },
		func(dst, src unsafe.Pointer) error {
			i := *(*int)(src)
			if i < 0 || i >= len(marks) {
				return fmt.Errorf("invalid chart mark index %d", i)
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
			swiftcall.Int(uintptr(p)),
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
