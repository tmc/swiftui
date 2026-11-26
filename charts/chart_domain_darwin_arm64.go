//go:build darwin && arm64

package charts

import (
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"runtime"
	"slices"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftgo/swiftstring"
	"github.com/tmc/swiftui/internal/chartsdomain"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartYDomain sets the order of categorical y values in a two-dimensional
// chart. It copies categories and forwards the sequence to native Charts,
// including repeated labels. An empty slice sets an explicit empty domain.
func YDomain(categories []string) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		categories = slices.Clone(categories)
		return viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
			c := chartsdomain.Default()
			if err := c.Err(); err != nil {
				return nil, fmt.Errorf("swiftui: open Charts domain bindings: %w", err)
			}
			lib := c.SwiftLibrary()
			domain, err := chartCategoryDomain(lib, categories)
			if err != nil {
				return nil, fmt.Errorf("swiftui: categorical y domain: %w", err)
			}
			defer domain.Close()
			root, err := erasedChartView(s, lib, v)
			if err != nil {
				return nil, err
			}
			defer root.Close()
			out, err := c.ChartYScaleDefault(viewcore.SwiftValue{Value: root}, viewcore.SwiftValue{Value: domain})
			if err != nil {
				return nil, fmt.Errorf("swiftui: set categorical chart y domain: %w", err)
			}
			defer out.Close()
			result, err := viewcore.CopySwiftValue(s.SwiftLibrary(), out.SwiftValue())
			if err != nil {
				return nil, fmt.Errorf("swiftui: categorical chart view: %w", err)
			}
			s.Track(result)
			return viewcore.SwiftValue{Value: result}, nil
		})
	}
}

func chartCategoryDomain(lib *swiftgo.Library, categories []string) (*swiftgo.Value, error) {
	builder, err := lib.ArrayBuilder("SS")
	if err != nil {
		return nil, err
	}
	if stride := builder.Stride(); stride != unsafe.Sizeof(swiftstring.String{}) {
		return nil, fmt.Errorf("unexpected Swift String stride %d", stride)
	}
	rt, err := lib.Runtime()
	if err != nil {
		return nil, err
	}
	typ, err := rt.TypeByMangledName("SaySSG")
	if err != nil {
		return nil, err
	}

	// Own all elements until Build transfers them into the Swift Array.
	values := make([]swiftstring.String, 0, len(categories))
	moved := false
	defer func() {
		if !moved {
			for _, value := range values {
				_ = value.Release()
			}
		}
	}()
	for i, category := range categories {
		value, err := swiftstring.FromUTF8(category)
		if err != nil {
			return nil, fmt.Errorf("category %d: %w", i, err)
		}
		values = append(values, value)
	}
	array, err := builder.Build(len(values), func(elements unsafe.Pointer) {
		copy(unsafe.Slice((*swiftstring.String)(elements), len(values)), values)
	})
	if err != nil {
		return nil, err
	}
	moved = true
	defer array.Release()

	return copyChartArray(lib, typ, array.Word())
}

func copyChartArray(lib *swiftgo.Library, typ swiftruntime.Type, word uintptr) (*swiftgo.Value, error) {
	// The Array's copy witness retains its buffer for library-owned storage.
	var pin runtime.Pinner
	pin.Pin(&word)
	defer pin.Unpin()
	return lib.NewValue(typ, func(dst unsafe.Pointer) error {
		return typ.Copy(dst, unsafe.Pointer(&word))
	})
}
