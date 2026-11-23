//go:build !darwin || !swiftui_stock_only

package charts

import (
	"testing"
	"time"

	"github.com/tmc/swiftui"
)

func TestPointMarkFidelityModsSpec(t *testing.T) {
	spec := PointMark(
		XFloat("Run", 7),
		YFloat("Score", 0.91),
	).
		Symbol(SymbolCircle).
		SymbolStroke(swiftui.RGB(1, 1, 1), 1.5).
		AnnotationOverflow(AnnotationOverflowFitPlot, AnnotationOverflowDisabled).
		AnnotationOffset(6, -4).
		AnnotationDeclutterLatest(3).
		AccessibilityLabel("kept experiment").
		AccessibilityValue("0.91").
		AccessibilityHidden(true).
		toSpec()

	var kinds []int32
	for _, mod := range spec.Mods {
		kinds = append(kinds, mod.Kind)
	}
	if len(kinds) == 0 {
		t.Fatal("mods = 0, want symbol/accessibility mods")
	}

	var foundStroke, foundOverflow, foundOffset, foundDeclutter, foundA11yLabel, foundA11yValue, foundA11yHidden bool
	for _, mod := range spec.Mods {
		switch mod.Kind {
		case int32(modSymbolStroke):
			foundStroke = true
			if mod.FloatV != 1.5 {
				t.Fatalf("symbol stroke width = %v, want 1.5", mod.FloatV)
			}
		case int32(modAnnotationOverflow):
			foundOverflow = true
		case int32(modAnnotationOffset):
			foundOffset = true
			if mod.FloatX != 6 || mod.FloatY != -4 {
				t.Fatalf("annotation offset = (%v,%v), want (6,-4)", mod.FloatX, mod.FloatY)
			}
		case int32(modAnnotationDeclutterLatest):
			foundDeclutter = true
			if mod.IntV != 3 {
				t.Fatalf("annotation declutter limit = %d, want 3", mod.IntV)
			}
		case int32(modAccessibilityLabel):
			foundA11yLabel = true
			if mod.Value != "kept experiment" {
				t.Fatalf("accessibility label = %q, want kept experiment", mod.Value)
			}
		case int32(modAccessibilityValue):
			foundA11yValue = true
			if mod.Value != "0.91" {
				t.Fatalf("accessibility value = %q, want 0.91", mod.Value)
			}
		case int32(modAccessibilityHidden):
			foundA11yHidden = true
			if mod.IntV != 1 {
				t.Fatalf("accessibility hidden = %d, want 1", mod.IntV)
			}
		}
	}
	if !foundStroke {
		t.Fatal("missing symbol stroke mod")
	}
	if !foundOverflow {
		t.Fatal("missing annotation overflow mod")
	}
	if !foundOffset {
		t.Fatal("missing annotation offset mod")
	}
	if !foundDeclutter {
		t.Fatal("missing annotation declutter mod")
	}
	if !foundA11yLabel {
		t.Fatal("missing accessibility label mod")
	}
	if !foundA11yValue {
		t.Fatal("missing accessibility value mod")
	}
	if !foundA11yHidden {
		t.Fatal("missing accessibility hidden mod")
	}
}

func TestExcludeFromLegendResolvesScaleBackedStyle(t *testing.T) {
	spec := Chart(
		PointMark(
			XFloat("Step", 1),
			YFloat("Score", 0.8),
		).ForegroundStyleBy("Series", "kept").ExcludeFromLegend(),
	).ChartForegroundStyleScale(
		StyleScale("kept", swiftui.RGB(0.2, 0.7, 0.3)),
	).builder.toSpec()

	if len(spec.Marks) != 1 {
		t.Fatalf("marks = %d, want 1", len(spec.Marks))
	}
	var hasFixed, hasLegendKey bool
	for _, mod := range spec.Marks[0].Mods {
		switch mod.Kind {
		case int32(modForegroundStyle):
			hasFixed = true
		case int32(modForegroundStyleBy):
			hasLegendKey = true
		}
	}
	if !hasFixed {
		t.Fatal("missing fixed foreground style after legend exclusion")
	}
	if hasLegendKey {
		t.Fatal("unexpected foreground-style-by mod after legend exclusion")
	}
}

func TestAxisStyleSpec(t *testing.T) {
	spec := Chart(
		PointMark(XFloat("Step", 1), YFloat("Score", 0.5)),
	).ChartXAxisStyle(
		AxisStyleForeground(swiftui.RGB(0.3, 0.4, 0.5)),
		AxisStyleOpacity(0.85),
	).ChartYAxisStyle(
		AxisStyleBackgroundColor(swiftui.RGBA(0.1, 0.1, 0.1, 0.05)),
	).builder.toSpec()

	if spec.XAxisStyle == nil || len(spec.XAxisStyle.Entries) != 2 {
		t.Fatalf("x axis style = %#v, want 2 entries", spec.XAxisStyle)
	}
	if got, want := spec.XAxisStyle.Entries[0].Kind, int32(axisStyleForegroundColor); got != want {
		t.Fatalf("x axis style first kind = %d, want %d", got, want)
	}
	if got, want := spec.XAxisStyle.Entries[1].Opacity, 0.85; got != want {
		t.Fatalf("x axis opacity = %v, want %v", got, want)
	}
	if spec.YAxisStyle == nil || len(spec.YAxisStyle.Entries) != 1 {
		t.Fatalf("y axis style = %#v, want 1 entry", spec.YAxisStyle)
	}
	if got, want := spec.YAxisStyle.Entries[0].Kind, int32(axisStyleBackgroundColor); got != want {
		t.Fatalf("y axis style kind = %d, want %d", got, want)
	}
}

func TestInteractionSpecs(t *testing.T) {
	x := NewOptionalNumberState(0, false)
	y := NewOptionalNumberState(0, false)
	xr := NewNumberRangeState(0, 0, false)
	scrollX := NewNumberState(2)
	scrollY := NewNumberState(5)
	defer x.Release()
	defer y.Release()
	defer xr.Release()
	defer scrollX.Release()
	defer scrollY.Release()

	spec := Chart(
		PointMark(XFloat("Step", 1), YFloat("Score", 0.5)),
	).ChartXSelection(x).
		ChartYSelection(y).
		ChartXSelectionRange(xr).
		ChartOverlay(CrosshairOverlay(x, y, swiftui.RGB(0.2, 0.4, 0.6), 1)).
		ChartBackground(SelectionBandBackgroundX(xr, swiftui.RGBA(0.2, 0.4, 0.6, 0.15))).
		ChartGesture(DragXSelectionGesture(x, 3)).
		ChartScrollTargetBehavior(ValueAlignedXYScrollTarget(10, 5, nil, nil, ValueAlignedLimitAlways)).
		ChartScrollPositionX(scrollX).
		ChartScrollPositionY(scrollY).
		ChartXVisibleDomain(VisibleDomainNumeric(20)).
		ChartYVisibleDomain(VisibleDomainTime(2 * time.Minute)).
		builder.toSpec()

	if spec.XSelection == nil || spec.YSelection == nil || spec.XSelectionRange == nil {
		t.Fatal("missing serialized selection state")
	}
	if spec.ScrollTarget == nil || spec.ScrollTarget.Kind != int32(scrollTargetBehaviorValueAlignedXYUnit) {
		t.Fatalf("scroll target = %#v, want value-aligned xy", spec.ScrollTarget)
	}
	if spec.XScrollBinding == nil || spec.YScrollBinding == nil {
		t.Fatal("missing serialized scroll bindings")
	}
	if spec.XVisibleLength == nil || spec.XVisibleLength.Number != 20 {
		t.Fatalf("x visible length = %#v, want 20", spec.XVisibleLength)
	}
	if spec.YVisibleLength == nil || spec.YVisibleLength.Kind != visibleDomainTime {
		t.Fatalf("y visible length = %#v, want time length", spec.YVisibleLength)
	}
	if got := len(spec.Overlays); got != 1 {
		t.Fatalf("overlays = %d, want 1", got)
	}
	if got := len(spec.Backgrounds); got != 1 {
		t.Fatalf("backgrounds = %d, want 1", got)
	}
	if spec.Gesture == nil || spec.Gesture.Kind != int32(proxyGestureDragXValue) {
		t.Fatalf("gesture = %#v, want drag x value", spec.Gesture)
	}
}

func TestReferenceLineYSpec(t *testing.T) {
	spec := ReferenceLineY(NumberValue("SLO", 180), "slo 180 ms").
		ForegroundStyle(swiftui.RGB(1, 0, 0)).
		LineStyle(Stroke(1.5, 4, 4)).
		toSpec()

	if got, want := spec.Kind, int32(markRule); got != want {
		t.Fatalf("kind = %d, want %d", got, want)
	}

	var foundAnnotation, foundLineStyle bool
	for _, mod := range spec.Mods {
		switch mod.Kind {
		case int32(modAnnotation):
			foundAnnotation = true
			if mod.ViewPtr == "" {
				t.Fatal("annotation view ptr = empty, want non-empty")
			}
		case int32(modLineStyle):
			foundLineStyle = true
			if mod.FloatV != 1.5 {
				t.Fatalf("line style width = %v, want 1.5", mod.FloatV)
			}
		}
	}
	if !foundAnnotation {
		t.Fatal("missing annotation mod")
	}
	if !foundLineStyle {
		t.Fatal("missing line style mod")
	}
}

func TestAnnotationCollisionKeepPriority(t *testing.T) {
	spec := Chart(
		PointMark(
			XFloat("Step", 1.00),
			YFloat("Score", 0.50),
		).TextAnnotation("newer", AnnotationTop).
			AnnotationCollision(AnnotationCollisionKeepPriority).
			AnnotationPriority(1),
		PointMark(
			XFloat("Step", 1.00),
			YFloat("Score", 0.50),
		).TextAnnotation("older-priority", AnnotationTop).
			AnnotationCollision(AnnotationCollisionKeepPriority).
			AnnotationPriority(3),
	).ChartXScaleDomain(NumberDomain(0.9, 1.1)).
		ChartYScaleDomain(NumberDomain(0.48, 0.52)).
		builder.toSpec()

	if len(spec.Marks) != 2 {
		t.Fatalf("marks = %d, want 2", len(spec.Marks))
	}
	var newerHasAnnotation, olderHasAnnotation bool
	for _, mod := range spec.Marks[0].Mods {
		if mod.Kind == int32(modAnnotation) {
			newerHasAnnotation = true
		}
	}
	for _, mod := range spec.Marks[1].Mods {
		if mod.Kind == int32(modAnnotation) {
			olderHasAnnotation = true
		}
	}
	if newerHasAnnotation {
		t.Fatal("newer lower-priority annotation unexpectedly preserved")
	}
	if !olderHasAnnotation {
		t.Fatal("older higher-priority annotation unexpectedly removed")
	}
}

func TestAnnotationDeclutterByDistance(t *testing.T) {
	spec := Chart(
		PointMark(
			XFloat("Step", 1),
			YFloat("Score", 0.50),
		).TextAnnotation("older", AnnotationTop).
			AnnotationDeclutterByDistance(0.2, 0.1),
		PointMark(
			XFloat("Step", 1.05),
			YFloat("Score", 0.54),
		).TextAnnotation("latest", AnnotationTop).
			AnnotationDeclutterByDistance(0.2, 0.1),
	).builder.toSpec()

	if len(spec.Marks) != 2 {
		t.Fatalf("marks = %d, want 2", len(spec.Marks))
	}
	var olderHasAnnotation, latestHasAnnotation bool
	for _, mod := range spec.Marks[0].Mods {
		if mod.Kind == int32(modAnnotation) {
			olderHasAnnotation = true
		}
	}
	for _, mod := range spec.Marks[1].Mods {
		if mod.Kind == int32(modAnnotation) {
			latestHasAnnotation = true
		}
	}
	if olderHasAnnotation {
		t.Fatal("older mark annotation unexpectedly preserved")
	}
	if !latestHasAnnotation {
		t.Fatal("latest mark annotation unexpectedly removed")
	}
}

func TestAnnotationOffsetChartCreatesAnchor(t *testing.T) {
	spec := Chart(
		PointMark(
			XFloat("Step", 10),
			YFloat("Score", 0.7),
		).TextAnnotation("kept", AnnotationTop).
			AnnotationOffsetChart(0.5, 0.1),
	).builder.toSpec()

	if len(spec.Marks) != 2 {
		t.Fatalf("marks = %d, want 2", len(spec.Marks))
	}
	var sourceHasAnnotation bool
	for _, mod := range spec.Marks[0].Mods {
		if mod.Kind == int32(modAnnotation) {
			sourceHasAnnotation = true
		}
	}
	if sourceHasAnnotation {
		t.Fatal("source mark annotation unexpectedly preserved")
	}
	var anchorHasAnnotation, anchorHidden bool
	if got := len(spec.Marks[1].Dims); got < 2 {
		t.Fatalf("anchor dims = %d, want at least 2", got)
	}
	if got, want := spec.Marks[1].Dims[0].Value.Number, 10.5; got != want {
		t.Fatalf("anchor x = %v, want %v", got, want)
	}
	if got, want := spec.Marks[1].Dims[1].Value.Number, 0.8; got < want-1e-9 || got > want+1e-9 {
		t.Fatalf("anchor y = %v, want %v", got, want)
	}
	for _, mod := range spec.Marks[1].Mods {
		switch mod.Kind {
		case int32(modAnnotation):
			anchorHasAnnotation = true
		case int32(modAccessibilityHidden):
			anchorHidden = mod.IntV == 1
		}
	}
	if !anchorHasAnnotation {
		t.Fatal("anchor annotation missing")
	}
	if !anchorHidden {
		t.Fatal("anchor accessibility hidden mod missing")
	}
}
