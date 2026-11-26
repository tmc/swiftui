//go:build darwin && arm64

package charts

import (
	"errors"
	"fmt"
	"github.com/tmc/swiftui"
	"github.com/tmc/swiftui/internal/viewcore"
	"slices"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftui/internal/chartsbind"
	"github.com/tmc/swiftui/internal/chartsdomain"
	"github.com/tmc/swiftui/internal/chartssector"
	"github.com/tmc/swiftui/internal/chartstraining"
	"github.com/tmc/swiftui/internal/swiftuibind"
)

// ChartMatrixCell sets the center and style of one numeric rectangle.
type ChartMatrixCell struct {
	X, Y  float64
	Color swiftui.Color
}

// ChartMatrixHighlight places a plus symbol and optional annotation.
type ChartMatrixHighlight struct {
	X, Y, Size, ZIndex float64
	Color              swiftui.Color
	Shadow             ChartMarkShadow
	Annotation         swiftui.View
}

// ChartNumericMatrix draws centered rectangles and a highlighted point.
// HalfSize controls both dimensions in data coordinates. Cells are copied.
func ChartNumericMatrix(xLabel, yLabel string, cells []ChartMatrixCell, halfSize, opacity, cornerRadius float64, highlight ChartMatrixHighlight) ChartView {
	cells = slices.Clone(cells)
	return ChartView{viewcore.NewView[swiftui.View](func(s *viewcore.Scope) (swiftuibind.View, error) {
		if !finiteChartCoordinate(halfSize) || halfSize <= 0 {
			return nil, fmt.Errorf("swiftui: chart matrix half size must be positive and finite")
		}
		c, p, a := chartsbind.Default(), chartssector.Default(), chartstraining.Default()
		if err := errors.Join(c.Err(), p.Err(), a.Err()); err != nil {
			return nil, err
		}
		marks := make([]chartsbind.ChartContent, 0, len(cells)+1)
		for _, cell := range cells {
			var coords [4]*chartsbind.PlottableValue[viewcore.SwiftValue]
			for i, value := range [4]float64{cell.X - halfSize, cell.X + halfSize, cell.Y - halfSize, cell.Y + halfSize} {
				if !finiteChartCoordinate(value) {
					return nil, fmt.Errorf("swiftui: nonfinite chart matrix coordinate")
				}
				label := xLabel
				if i >= 2 {
					label = yLabel
				}
				coordinate, err := chartCoordinate(s, c, label, value)
				if err != nil {
					return nil, err
				}
				coords[i] = coordinate
			}
			mark, err := c.RectangleMark().NewXStartXEndYStartYEndPlottableValuePlottableValuePlottableValuePlottableValue(coords[0], coords[1], coords[2], coords[3])
			if err != nil {
				return nil, err
			}
			s.Track(mark)
			colored, err := styleDateChartMark(s, c, a, mark, "", DateChartMark{Color: &cell.Color, Opacity: &opacity})
			if err != nil {
				return nil, err
			}
			rounded, err := roundCategoryBar(s, p, colored, cornerRadius)
			if err != nil {
				return nil, err
			}
			marks = append(marks, rounded)
		}
		point, err := matrixChartHighlight(s, c, a, xLabel, yLabel, highlight)
		if err != nil {
			return nil, err
		}
		marks = append(marks, point)
		return renderChartMarks(s, c, marks)
	})}
}

func matrixChartHighlight(s *viewcore.Scope, c *chartsbind.Library, a *chartstraining.Library, xLabel, yLabel string, config ChartMatrixHighlight) (chartsbind.ChartContent, error) {
	if !finiteChartCoordinate(config.X) || !finiteChartCoordinate(config.Y) {
		return nil, fmt.Errorf("swiftui: nonfinite chart matrix highlight")
	}
	x, err := chartCoordinate(s, c, xLabel, config.X)
	if err != nil {
		return nil, err
	}
	y, err := chartCoordinate(s, c, yLabel, config.Y)
	if err != nil {
		return nil, err
	}
	point, err := c.PointMark().NewXY(x, y)
	if err != nil {
		return nil, err
	}
	s.Track(point)
	colored, err := styleDateChartMark(s, c, a, point, "", DateChartMark{Color: &config.Color})
	if err != nil {
		return nil, err
	}
	shapes := chartsdomain.Default()
	plus := shapes.BasicChartSymbolShape().Plus()
	defer plus.Close()
	if plus == nil {
		return nil, errors.Join(shapes.Err(), swiftgo.ErrClosed)
	}
	shape, err := viewcore.CopySwiftValue(c.SwiftLibrary(), plus.SwiftValue())
	if err != nil {
		return nil, err
	}
	defer shape.Close()
	symbol, err := c.Symbol(colored, viewcore.SwiftValue{Value: shape})
	if err != nil {
		return nil, err
	}
	s.Track(symbol)
	sized, err := c.SymbolSize(symbol, config.Size)
	if err != nil {
		return nil, err
	}
	s.Track(sized)
	shadow, err := chartSectorShadow(s, c, sized, config.Shadow)
	if err != nil {
		return nil, err
	}
	s.Track(shadow)
	above, err := c.ZIndex(shadow, config.ZIndex)
	if err != nil {
		return nil, err
	}
	s.Track(above)
	if !config.Annotation.IsEmpty() {
		return annotateChartMarkAligned(s, c, above, AnnotationTopTrailing, swiftui.AlignTrailing, config.Annotation, false)
	}
	return above, nil
}
