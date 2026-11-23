//go:build darwin && arm64

package pure

import (
	"slices"

	"github.com/tmc/swiftui/pure/internal/chartsaxis"
)

// ChartXCategoryValues draws native ticks and labels at exactly values.
func (v View) ChartXCategoryValues(values []string) View {
	return chartExplicitAxis(v, chartExplicitX, "SS", values)
}

// ChartYIntegerValues draws native ticks, labels and dashed grid at values.
func (v View) ChartYIntegerValues(values []int) View {
	return chartExplicitAxis(v, chartExplicitY, "Si", values)
}

// ChartXNumberValues draws native ticks and labels at numeric coordinates.
func (v View) ChartXNumberValues(values []float64) View {
	return chartExplicitAxis(v, chartExplicitNumericX, "Sd", values)
}

// ChartYNumberValues draws native ticks and labels at numeric coordinates.
func (v View) ChartYNumberValues(values []float64) View {
	return chartExplicitAxis(v, chartExplicitNumericY, "Sd", values)
}

// ChartXCategoryLabels draws native labels without tick strokes at values.
func (v View) ChartXCategoryLabels(values []string) View {
	return chartExplicitAxis(v, chartExplicitXLabels, "SS", values)
}

// ChartXCategoryTicksAt draws default ticks and labels at explicit categories.
func (v View) ChartXCategoryTicksAt(values []string) View {
	return chartExplicitAxis(v, chartExplicitNumericX, "SS", values)
}

// ChartYGridAxis draws dashed grid lines and labels at automatic Y positions.
func (v View) ChartYGridAxis(count int) View {
	return v.chartTrainingAxis(chartAutomaticGridLabels, count)
}

// ChartYGridStrideLabels draws dashed grid lines and labels at rounded Y strides.
func (v View) ChartYGridStrideLabels(step int) View {
	return v.chartTrainingAxis(chartRoundedGridLabels, step)
}

// ChartXCategoryAxisLabels draws native categorical X labels without tick strokes.
func (v View) ChartXCategoryAxisLabels() View {
	return v.chartTrainingAxis(chartAutomaticXLabels, 1)
}

// ChartYCategoryAxisLabels draws native categorical labels without ticks or grid.
func (v View) ChartYCategoryAxisLabels() View {
	return v.chartTrainingAxis(chartAutomaticYLabels, 1)
}

// ChartYNumberGridValues uses explicitly positioned numeric labels, ticks and grid lines.
func (v View) ChartYNumberGridValues(values []float64) View {
	return chartExplicitAxis(v, chartExplicitNumericGridY, "Sd", values)
}

// ChartYNumberGridLabels draws dashed lines and labels at explicit numeric positions.
func (v View) ChartYNumberGridLabels(values []float64) View {
	return chartExplicitAxis(v, chartExplicitNumericGridLabelsY, "Sd", values)
}

// ChartYUnroundedGridStrideLabels draws the numeric major grid and labels at unrounded strides.
func (v View) ChartYUnroundedGridStrideLabels(step int) View {
	return v.chartTrainingAxis(chartUnroundedGridLabels, step)
}

func chartExplicitAxis[T string | int | float64](v View, style chartAxisStyle, metadata string, values []T) View {
	values = slices.Clone(values)
	return v.chartStyledAxis(style, func(s *Scope, c *chartsaxis.Library, preset *chartsaxis.AxisMarkPreset, position *chartsaxis.AxisMarkPosition, builder chartAxisBuilder) (*chartAxisMarks, error) {
		lib := c.SwiftLibrary()
		element, err := lib.TypeByMangledName(metadata)
		if err != nil {
			return nil, err
		}
		owner := NewScope(s.lib)
		defer owner.Close()
		array := chartsaxis.SwiftArray[swiftValue]{ElementType: element, Elements: make([]swiftValue, 0, len(values))}
		for _, value := range values {
			box, err := materializeComparable(owner, value)
			if err != nil {
				return nil, err
			}
			copy, err := copyChartValue(lib, box.Value)
			if err != nil {
				return nil, err
			}
			defer copy.Close()
			array.Elements = append(array.Elements, swiftValue{copy})
		}
		return c.AxisMarks().NewPresetPositionValuesContentAxisMarkPresetAxisMarkPositionGenericArrayClosure(preset, position, array, builder)
	})
}
