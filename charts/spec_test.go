package charts

import (
	"testing"
	"time"
)

func TestErrorBarMarkSpec(t *testing.T) {
	spec := ErrorBarMark(
		XFloatRange("CI", 1.2, 1.8),
		YString("Series", "kept"),
		HeightFixed(8),
	).toSpec()

	if spec.Kind != int32(markGroup) {
		t.Fatalf("kind = %d, want %d", spec.Kind, markGroup)
	}
	if len(spec.Children) != 3 {
		t.Fatalf("children = %d, want 3", len(spec.Children))
	}
	if spec.Children[0].Kind != int32(markRule) {
		t.Fatalf("first child kind = %d, want %d", spec.Children[0].Kind, markRule)
	}
	if spec.Children[1].Kind != int32(markRectangle) || spec.Children[2].Kind != int32(markRectangle) {
		t.Fatalf("cap mark kinds = %d,%d, want rectangle,rectangle", spec.Children[1].Kind, spec.Children[2].Kind)
	}
}

func TestBoxPlotMarkSpec(t *testing.T) {
	spec := BoxPlotMark(
		YString("Benchmark", "Encode/small"),
		Minimum(NumberValue("Min", 10)),
		Q1(NumberValue("Q1", 12)),
		Median(NumberValue("Median", 14)),
		Q3(NumberValue("Q3", 16)),
		Maximum(NumberValue("Max", 19)),
	).toSpec()

	if spec.Kind != int32(markGroup) {
		t.Fatalf("kind = %d, want %d", spec.Kind, markGroup)
	}
	if len(spec.Children) != 5 {
		t.Fatalf("children = %d, want 5", len(spec.Children))
	}
}

func TestAxisValueLabelsSpec(t *testing.T) {
	spec := Chart(
		PointMark(
			XFloat("Step", 1),
			YFloat("Loss", 0.42),
		),
	).ChartXAxis(AxisMarks(
		AxisGridLines(),
		AxisValueLabels(PercentFormat(1)),
	)).builder.toSpec()

	if spec.XAxis == nil {
		t.Fatal("xAxis = nil")
	}
	if got, want := spec.XAxis.ValueFormat.Kind, int32(valueFormatPercent); got != want {
		t.Fatalf("value format kind = %d, want %d", got, want)
	}
	if got, want := spec.XAxis.ValueFormat.Precision, 1; got != want {
		t.Fatalf("value format precision = %d, want %d", got, want)
	}
}

func TestSymbolSizeConvenience(t *testing.T) {
	d := PointMark(
		XFloat("Step", 1),
		YFloat("Score", 0.5),
	).SymbolDiameter(10).toSpec()
	r := PointMark(
		XFloat("Step", 2),
		YFloat("Score", 0.6),
	).SymbolRadius(5).toSpec()

	var diamArea, radiusArea float64
	for _, mod := range d.Mods {
		if mod.Kind == int32(modSymbolSize) {
			diamArea = mod.FloatV
		}
	}
	for _, mod := range r.Mods {
		if mod.Kind == int32(modSymbolSize) {
			radiusArea = mod.FloatV
		}
	}
	if diamArea == 0 || radiusArea == 0 {
		t.Fatal("missing symbol size mods")
	}
	if diamArea != radiusArea {
		t.Fatalf("diameter area %v != radius area %v, want equal", diamArea, radiusArea)
	}
}

func TestAxisTickHelpers(t *testing.T) {
	cfg := AxisMarks(
		AxisTickCount(5),
		AxisTickMinimumStride(0.1, 4),
		AxisTickStrideRounded(0.25, true, false),
	)
	spec := cfg.toSpec()
	if got, want := spec.Values.Kind, int32(axisValuesNumericStride); got != want {
		t.Fatalf("axis values kind = %d, want %d", got, want)
	}
	if got, want := spec.Values.Step, 0.25; got != want {
		t.Fatalf("axis values step = %v, want %v", got, want)
	}
	if !spec.Values.RoundLowerBound || spec.Values.RoundUpperBound {
		t.Fatalf("axis rounding = (%v,%v), want (true,false)", spec.Values.RoundLowerBound, spec.Values.RoundUpperBound)
	}
}

func TestPlotInsetSpec(t *testing.T) {
	spec := Chart(
		PointMark(XFloat("Step", 1), YFloat("Score", 0.5)),
	).ChartPlotStyle(
		PlotInset(6, 10, 8, 12),
	).builder.toSpec()

	if len(spec.Plot) != 1 {
		t.Fatalf("plot styles = %d, want 1", len(spec.Plot))
	}
	entry := spec.Plot[0]
	if got, want := entry.Kind, int32(plotStyleInset); got != want {
		t.Fatalf("plot style kind = %d, want %d", got, want)
	}
	if entry.Top != 6 || entry.Right != 10 || entry.Bottom != 8 || entry.Left != 12 {
		t.Fatalf("plot inset = (%v,%v,%v,%v), want (6,10,8,12)", entry.Top, entry.Right, entry.Bottom, entry.Left)
	}
}

func TestVectorizedPlotsUseVectorizedKinds(t *testing.T) {
	point := PointPlot(
		PlotPoint(NumberValue("Step", 1), NumberValue("Score", 0.5)),
	).toSpec()
	if got, want := point.Kind, int32(markPointPlot); got != want {
		t.Fatalf("point plot kind = %d, want %d", got, want)
	}
	if got, want := len(point.PointData), 1; got != want {
		t.Fatalf("point plot data = %d, want %d", got, want)
	}

	rect := RectanglePlot(
		PlotRectangleXY(NumberValue("X", 1), NumberValue("Y", 2), MarkDimensionFixed(8), MarkDimensionInset(2)),
	).toSpec()
	if got, want := rect.Kind, int32(markRectanglePlot); got != want {
		t.Fatalf("rectangle plot kind = %d, want %d", got, want)
	}
	if got, want := len(rect.RectangleData), 1; got != want {
		t.Fatalf("rectangle plot data = %d, want %d", got, want)
	}

	rule := RulePlot(
		PlotRuleXRange(NumberValue("Start", 1), NumberValue("End", 3), NumberValue("Y", 2)),
	).toSpec()
	if got, want := rule.Kind, int32(markRulePlot); got != want {
		t.Fatalf("rule plot kind = %d, want %d", got, want)
	}
	if got, want := len(rule.RuleData), 1; got != want {
		t.Fatalf("rule plot data = %d, want %d", got, want)
	}
}

func TestInitialYScrollHelpers(t *testing.T) {
	date := time.Unix(1_700_000_000, 0)
	numberSpec := Chart().ChartScrollPositionInitialYNumber(7).builder.toSpec()
	if numberSpec.ScrollPosition == nil || numberSpec.ScrollPosition.Axis != int32(scrollPositionAxisY) || numberSpec.ScrollPosition.Number != 7 {
		t.Fatalf("numeric y scroll position = %#v, want y=7", numberSpec.ScrollPosition)
	}
	dateSpec := Chart().ChartScrollPositionInitialYDate(date).builder.toSpec()
	if dateSpec.ScrollPosition == nil || dateSpec.ScrollPosition.Axis != int32(scrollPositionAxisY) || dateSpec.ScrollPosition.Time != date.UnixMilli() {
		t.Fatalf("date y scroll position = %#v, want y date", dateSpec.ScrollPosition)
	}
	lengthSpec := Chart().ChartYVisibleDomainLength(12).builder.toSpec()
	if lengthSpec.YVisibleLength == nil || lengthSpec.YVisibleLength.Number != 12 {
		t.Fatalf("y visible length = %#v, want 12", lengthSpec.YVisibleLength)
	}
}
