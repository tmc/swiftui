//go:build darwin && arm64

package swiftui

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"runtime"
	"sync"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftclosure"
	"github.com/tmc/swiftgo/swiftstring"
	sdk "github.com/tmc/swiftui/internal/swiftuibind"
)

//go:embed internal/gen/richcontrols_plans.gen.json
var richControlPlanData []byte

var richControlPlans = sync.OnceValues(func() (map[string]swiftcall.Plan, error) {
	var plans map[string]swiftcall.Plan
	err := json.Unmarshal(richControlPlanData, &plans)
	return plans, err
})

// Gauge returns a SwiftUI gauge showing value in the range zero to one.
func Gauge(label string, value float64) View {
	return gauge(value, 0, 1, label)
}

// GaugeRange displays the current value of state in the given range.
func GaugeRange(label string, state *State[float64], lower, upper float64) View {
	return DynamicView(state, func(value float64) View { return gauge(value, lower, upper, label) })
}

func gauge(value, lower, upper float64, label string) View {
	return View{build: func(s *Scope) (sdk.View, error) {
		if math.IsNaN(value) || math.IsInf(value, 0) || !(lower < upper) ||
			math.IsInf(lower, 0) || math.IsInf(upper, 0) {
			return nil, fmt.Errorf("swiftui: gauge requires a finite value and increasing finite bounds")
		}
		plans, err := richControlPlans()
		if err != nil {
			return nil, err
		}
		lib := s.lib.SwiftLibrary()
		number, err := materializeComparable(s, value)
		if err != nil {
			return nil, err
		}
		rng, err := lib.TypeByMangledName("SNySdG")
		if err != nil {
			return nil, err
		}
		offsets, err := rng.FieldOffsets()
		if err != nil {
			return nil, err
		}
		if len(offsets) != 2 {
			return nil, fmt.Errorf("swiftui: expected two ClosedRange fields, got %d", len(offsets))
		}
		bounds, err := lib.NewValue(rng, func(p unsafe.Pointer) error {
			*(*float64)(unsafe.Add(p, offsets[0])) = lower
			*(*float64)(unsafe.Add(p, offsets[1])) = upper
			return nil
		})
		if err != nil {
			return nil, err
		}
		defer bounds.Close()
		numberType := number.Type()
		floating, err := s.lib.Protocol("$sSBMp")
		if err != nil {
			return nil, err
		}
		witness, err := numberType.WitnessTable(floating)
		if err != nil {
			return nil, err
		}
		return richTextControl(s, plans["gauge"], "7SwiftUI5GaugeVyAA4TextVAA9EmptyViewVA2GG", label,
			[]*swiftgo.Value{number.Value, bounds}, numberType.Pointer(), witness)
	}}
}

// Link returns a SwiftUI link. If Foundation rejects the URL, it shows
// the title as text.
func Link(title, address string) View {
	return View{build: func(s *Scope) (sdk.View, error) {
		plans, err := richControlPlans()
		if err != nil {
			return nil, err
		}
		url, err := richURL(s, plans["url"], address)
		if err != nil {
			return nil, err
		}
		if url == nil {
			return Text(title).materialize(s)
		}
		defer url.Close()
		return richTextControl(s, plans["link"], "7SwiftUI4LinkVyAA4TextVG", title,
			[]*swiftgo.Value{url}, 0, 0)
	}}
}

// AsyncImage returns a SwiftUI asynchronous image with the platform's default
// placeholder and a scale of one.
func AsyncImage(address string) View {
	return View{build: func(s *Scope) (sdk.View, error) {
		plans, err := richControlPlans()
		if err != nil {
			return nil, err
		}
		url, err := richURL(s, plans["url"], address)
		if err != nil {
			return nil, err
		}
		defer url.Close()
		lib := s.lib.SwiftLibrary()
		urlType, err := lib.TypeByMangledName("10Foundation3URLV")
		if err != nil {
			return nil, err
		}
		optional, err := lib.WrapOptionalValue(urlType, url)
		if err != nil {
			return nil, err
		}
		defer optional.Destroy()
		bound, err := lib.Bind(plans["asyncImage"])
		if err != nil {
			return nil, err
		}
		typ, err := lib.TypeByMangledName("7SwiftUI10AsyncImageVyAA0D0VG")
		if err != nil {
			return nil, err
		}
		view, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
			_, err := bound.Execute(0, uintptr(dst), []swiftcall.Arg{
				swiftcall.Int(uintptr(optional.Pointer())),
				swiftcall.Float64(1),
			})
			if err == nil {
				optional.Discard()
			}
			return err
		})
		runtime.KeepAlive(optional)
		if err != nil {
			return nil, err
		}
		s.Track(view)
		return swiftValue{view}, nil
	}}
}

func richURL(s *Scope, plan swiftcall.Plan, address string) (*swiftgo.Value, error) {
	lib := s.lib.SwiftLibrary()
	typ, err := lib.TypeByMangledName("10Foundation3URLV")
	if err != nil {
		return nil, err
	}
	bound, err := lib.Bind(plan)
	if err != nil {
		return nil, err
	}
	str, err := swiftstring.FromUTF8(address)
	if err != nil {
		return nil, err
	}
	defer str.Release()
	url, _, err := lib.NewOptionalValue(typ, func(dst unsafe.Pointer) error {
		_, err := bound.Execute(0, uintptr(dst), []swiftcall.Arg{{
			Kind: swiftcall.KindInt, Lo: uintptr(str.CountAndFlags), Hi: str.Object,
		}})
		return err
	})
	return url, err
}

func richTextControl(s *Scope, plan swiftcall.Plan, typeName, label string, values []*swiftgo.Value, extraType, extraWitness uintptr) (sdk.View, error) {
	lib := s.lib.SwiftLibrary()
	text := s.lib.Text().NewVerbatim(label)
	if text == nil {
		return nil, s.valueError()
	}
	defer text.Close()
	source := text.SwiftValue()
	textType := source.Type()
	proto, err := s.lib.ViewProtocol()
	if err != nil {
		return nil, err
	}
	witness, err := textType.WitnessTable(proto)
	if err != nil {
		return nil, err
	}
	copyLabel := func(dst unsafe.Pointer) error {
		return source.Borrow(func(ptr unsafe.Pointer) error { return textType.Copy(dst, ptr) })
	}
	closure, err := swiftclosure.LendEscapingValueResultFunc(textType, copyLabel, copyLabel)
	if err != nil {
		return nil, err
	}
	defer closure.Close()
	bound, err := lib.Bind(plan)
	if err != nil {
		return nil, err
	}
	typ, err := lib.TypeByMangledName(typeName)
	if err != nil {
		return nil, err
	}
	args := make([]swiftcall.Arg, 0, len(values)+1)
	for _, value := range values {
		ptr, err := value.Pointer()
		if err != nil {
			return nil, err
		}
		args = append(args, swiftcall.Int(uintptr(ptr)))
	}
	args = append(args, swiftcall.Arg{Kind: swiftcall.KindInt, Lo: closure.Function(), Hi: closure.Context()})
	hidden := []uintptr{textType.Pointer(), witness}
	if extraType != 0 {
		hidden = []uintptr{textType.Pointer(), extraType, witness, extraWitness}
	}
	view, err := lib.NewValue(typ, func(dst unsafe.Pointer) error {
		_, err := bound.Execute(0, uintptr(dst), args, hidden...)
		runtime.KeepAlive(values)
		if err == nil {
			for _, value := range values {
				value.Discard()
			}
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := closure.Err(); err != nil {
		_ = view.Close()
		return nil, err
	}
	s.Track(view)
	return swiftValue{view}, nil
}
