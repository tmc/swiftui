//go:build darwin && arm64

package charts

import (
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"

	"github.com/tmc/swiftui/internal/chartsaxis"
)

// ChartXCategoryValues draws native ticks and labels at exactly values.
func XCategoryValues(values []string) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartExplicitAxis(v, chartExplicitX, "SS", values)
	}
}

// ChartYIntegerValues draws native ticks, labels and dashed grid at values.
func YIntegerValues(values []int) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartExplicitAxis(v, chartExplicitY, "Si", values)
	}
}

// ChartXNumberValues draws native ticks and labels at numeric coordinates.
func XNumberValues(values []float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartExplicitAxis(v, chartExplicitNumericX, "Sd", values)
	}
}

// ChartYNumberValues draws native ticks and labels at numeric coordinates.
func YNumberValues(values []float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartExplicitAxis(v, chartExplicitNumericY, "Sd", values)
	}
}

// ChartXCategoryLabels draws native labels without tick strokes at values.
func XCategoryLabels(values []string) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartExplicitAxis(v, chartExplicitXLabels, "SS", values)
	}
}

// ChartXCategoryTicksAt draws default ticks and labels at explicit categories.
func XCategoryTicksAt(values []string) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartExplicitAxis(v, chartExplicitNumericX, "SS", values)
	}
}

// ChartYGridAxis draws dashed grid lines and labels at automatic Y positions.
func YGridAxis(count int) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartTrainingAxis(v, chartAutomaticGridLabels, count)
	}
}

// ChartYGridStrideLabels draws dashed grid lines and labels at rounded Y strides.
func YGridStrideLabels(step int) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartTrainingAxis(v, chartRoundedGridLabels, step)
	}
}

// ChartXCategoryAxisLabels draws native categorical X labels without tick strokes.
func XCategoryAxisLabels() swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartTrainingAxis(v, chartAutomaticXLabels, 1)
	}
}

// ChartYCategoryAxisLabels draws native categorical labels without ticks or grid.
func YCategoryAxisLabels() swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartTrainingAxis(v, chartAutomaticYLabels, 1)
	}
}

// ChartYNumberGridValues uses explicitly positioned numeric labels, ticks and grid lines.
func YNumberGridValues(values []float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartExplicitAxis(v, chartExplicitNumericGridY, "Sd", values)
	}
}

// ChartYNumberGridLabels draws dashed lines and labels at explicit numeric positions.
func YNumberGridLabels(values []float64) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartExplicitAxis(v, chartExplicitNumericGridLabelsY, "Sd", values)
	}
}

// ChartYUnroundedGridStrideLabels draws the numeric major grid and labels at unrounded strides.
func YUnroundedGridStrideLabels(step int) swiftui.Modifier {
	return func(v swiftui.View) swiftui.View {
		return chartTrainingAxis(v, chartUnroundedGridLabels, step)
	}
}

func chartExplicitAxis[T string | int | float64](v swiftui.View, style chartAxisStyle, metadata string, values []T) swiftui.View {
	values = slices.Clone(values)
	return chartStyledAxis(v, style, func(s *viewcore.Scope, c *chartsaxis.Library, preset *chartsaxis.AxisMarkPreset, position *chartsaxis.AxisMarkPosition, builder chartAxisBuilder) (*chartAxisMarks, error) {
		lib := c.SwiftLibrary()
		element, err := lib.TypeByMangledName(metadata)
		if err != nil {
			return nil, err
		}
		owner := viewcore.NewScope(s.Lib())
		defer owner.Close()
		array := chartsaxis.SwiftArray[viewcore.SwiftValue]{ElementType: element, Elements: make([]viewcore.SwiftValue, 0, len(values))}
		for _, value := range values {
			box, err := viewcore.MaterializeComparable(owner, value)
			if err != nil {
				return nil, err
			}
			copy, err := viewcore.CopySwiftValue(lib, box.Value)
			if err != nil {
				return nil, err
			}
			defer copy.Close()
			array.Elements = append(array.Elements, viewcore.SwiftValue{Value: copy})
		}
		return c.AxisMarks().NewPresetPositionValuesContentAxisMarkPresetAxisMarkPositionGenericArrayClosure(preset, position, array, builder)
	})
}
