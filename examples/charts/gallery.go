//go:build darwin && arm64

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

type galleryEntry struct {
	slug string
	card showcaseCard
}

func galleryEntries() []galleryEntry {
	return []galleryEntry{
		{slug: "weather", card: galleryWeatherCard()},
		{slug: "stocks", card: galleryStocksCard()},
		{slug: "health", card: galleryHealthCard()},
		{slug: "storage", card: galleryStorageCard()},
	}
}

func galleryScreen() ui.View {
	entries := galleryEntries()
	return showcaseScreen(galleryTitle, gallerySummary, galleryBadges(),
		highlightsSection("Apple App Classics", "Weather range bars and Stocks intraday trend built with native Swift Charts marks and scales.",
			entries[0].card.contents(true), entries[1].card.contents(false)),
		highlightsSection("Health & Proportional Views", "Heart rate variability intervals and an iOS Storage donut with a centered capacity readout.",
			entries[2].card.contents(false), entries[3].card.contents(false),
			showcaseCoverageBand(screenCoverageTitle, galleryCoverageLines()...)))
}

func renderGalleryPNGs(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create gallery output dir: %w", err)
	}
	for _, entry := range galleryEntries() {
		out := filepath.Join(dir, entry.slug+".png")
		if err := ui.RenderPNG(out, entry.card.chart, entry.card.width, entry.card.height, 1); err != nil {
			return fmt.Errorf("render gallery %s: %w", entry.slug, err)
		}
	}
	return nil
}

func galleryWeatherCard() showcaseCard {
	return showcaseCard{
		title:    galleryWeatherTitle,
		summary:  galleryWeatherSummary,
		features: galleryWeatherFeatures,
		chart:    galleryWeatherChart(),
		width:    chartWidth,
		height:   260,
	}
}

func galleryWeatherChart() ui.View {
	days := galleryWeatherData()
	order := make([]string, len(days))
	ranges := make([]charts.CategoryRange, len(days))
	annotations := make([]charts.ChartIntervalAnnotation, 0, len(days))
	for i, d := range days {
		order[i] = d.Day
		ranges[i] = charts.CategoryRange{Category: d.Day, Start: d.Low, End: d.High}
		annotations = append(annotations, charts.ChartIntervalAnnotation{
			Series:    0,
			Index:     i,
			Target:    charts.ChartAnnotationTargetRange,
			Text:      fmt.Sprintf("%s–%s", d.LowNote, d.HighNote),
			Placement: charts.ChartAnnotationPlacementTrailing,
			OffsetX:   4,
			FitPlot:   true,
		})
	}
	series := []charts.CategoryIntervalSeries{
		{Name: "Forecast", Ranges: ranges},
	}
	rangeOpacity := 0.92
	opts := charts.ChartIntervalOptions{
		Annotations:       annotations,
		RangeOpacity:      &rangeOpacity,
		RangeCornerRadius: 6,
		Reference: &charts.ChartVerticalReference{
			Label:     "Normal",
			X:         64,
			Color:     ui.ColorRGB(0.45, 0.72, 0.98),
			LineWidth: 1.4,
			Dash:      []float64{4, 4},
		},
	}
	style := charts.ChartSeriesStyle{
		Colors: []charts.ChartSeriesColor{
			{Name: "Forecast", Color: ui.ColorRGB(0.96, 0.56, 0.18)},
		},
	}
	chart := charts.GroupedCategoryIntervalChartWithOptions("Temperature", "Day", "Series", series, style, opts).View().
		Apply(charts.YDomain(order)).
		Apply(charts.XScale(&charts.NumericDomain{Lower: 42, Upper: 88}, charts.ScaleLinear)).
		Apply(charts.YCategoryAxisLabels()).
		Apply(charts.XNumericAxis(func(v float64) string { return fmt.Sprintf("%.0f°F", v) })).
		Apply(charts.XAxisLabel("daily low – high")).
		Apply(charts.YAxisLabel("day", charts.AxisLabelSpacing(4))).
		Apply(charts.LegendHidden())
	return showcasePlotChrome(chart, "64°F seasonal normal")
}

func galleryStocksCard() showcaseCard {
	return showcaseCard{
		title:    galleryStocksTitle,
		summary:  galleryStocksSummary,
		features: galleryStocksFeatures,
		chart:    galleryStocksChart(),
		width:    chartWidth,
		height:   tallChart,
	}
}

func galleryStocksChart() ui.View {
	open, ticks := galleryStocksData()
	marks := make([]charts.DateChartMark, 0, len(ticks)*2+2)
	areaGreen := ui.ColorRGBA(0.20, 0.78, 0.35, 0.24)
	lineGreen := ui.ColorRGB(0.20, 0.78, 0.35)
	prevGray := ui.ColorRGB(0.60, 0.65, 0.72)
	areaOpacity := 0.85

	for _, tick := range ticks {
		marks = append(marks,
			charts.DateChartMark{
				Kind: charts.DateAreaMark, At: tick.At, YLabel: "Price", Value: tick.Price,
				Color: &areaGreen, Interpolation: charts.DateInterpolationCatmullRom,
				InterpolationValue: 0.35, AlignPlot: true, Opacity: &areaOpacity,
			},
			charts.DateChartMark{
				Kind: charts.DateLineMark, At: tick.At, YLabel: "Price", Value: tick.Price,
				Series: "AAPL", Color: &lineGreen, Interpolation: charts.DateInterpolationMonotone,
				StrokeWidth: 2.6,
			},
		)
	}
	marks = append(marks, charts.DateChartMark{
		Kind: charts.DateHorizontalRuleMark, YLabel: "PrevClose", Value: galleryStocksPrevClose,
		Color: &prevGray, StrokeWidth: 1.4, Dash: []float64{5, 4},
	})

	last := ticks[len(ticks)-1]
	deltaPct := 100 * (last.Price - galleryStocksPrevClose) / galleryStocksPrevClose
	callout := showcasePill(fmt.Sprintf("AAPL $%.2f  +%.2f%%", last.Price, deltaPct)).Offset(-96, -8)
	shadow := charts.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.24), Radius: 6, Y: 2}
	marks = append(marks, charts.DateChartMark{
		Kind: charts.DatePointMark, At: last.At, YLabel: "Price", Value: last.Price,
		Color: &lineGreen, PointSymbol: &charts.ChartPointSymbol{Shape: charts.ChartSymbolCircle, Size: 68},
		Shadow: &shadow, ZIndex: 5, Annotation: &callout,
	})

	chart := charts.DateSeriesChart("Time", "Ticker", charts.TimeUnitMinute, marks).View().
		Apply(charts.XDateScale(charts.DateDomain{Lower: open, Upper: last.At.Add(25 * time.Minute)}, charts.ScaleLinear)).
		Apply(charts.YScale(&charts.NumericDomain{Lower: 223, Upper: 232.2}, charts.ScaleLinear)).
		Apply(charts.XHourMinuteAxis(60)).
		Apply(charts.YFormattedGridStride(2, func(v float64) string { return fmt.Sprintf("$%.0f", v) })).
		Apply(charts.XAxisLabel("market hours (ET)")).
		Apply(charts.YAxisLabel("price (USD)", charts.AxisLabelSpacing(4))).
		Apply(charts.LegendHidden())
	return chart.Apply(charts.PlotStyle(func(plot ui.View) ui.View {
		badge := showcasePill("prev close $224.80")
		overlay := ui.VStack(ui.HStack(badge, ui.Spacer()), ui.Spacer()).Padding(8).FillSize()
		return plot.
			Clipped().
			BackgroundColor(ui.ColorRGBA(0.07, 0.09, 0.12, 0.16)).
			Border(ui.ColorRGBA(0.88, 0.90, 0.94, 0.16), 1).
			Background(ui.ColorRGB(0.12, 0.15, 0.18).View().Opacity(0.09)).
			Overlay(overlay)
	}))
}

func galleryHealthCard() showcaseCard {
	return showcaseCard{
		title:    galleryHealthTitle,
		summary:  galleryHealthSummary,
		features: galleryHealthFeatures,
		chart:    galleryHealthChart(),
		width:    chartWidth,
		height:   tallChart,
	}
}

func galleryHealthChart() ui.View {
	marker := ui.Circle().Overlay(ui.Circle().StrokeBorder(1.4).ForegroundStyle(ui.ColorRGB(0.96, 0.98, 1.0)))
	data := galleryHealthData()
	rows := make([]charts.CategoryUncertainty, len(data))
	for i, item := range data {
		row := charts.CategoryUncertainty{
			Category: item.Hour,
			Series:   item.Series,
			Lower:    item.Low,
			Mean:     item.Mean,
			Upper:    item.High,
		}
		if item.Hour == "6p" && item.Series == "Today" {
			row.Annotation = showcasePill("workout peak 154 bpm").Offset(-52, -26)
		}
		rows[i] = row
	}
	chart := charts.CategoryUncertaintyChart("Hour", "BPM", "Metric", rows, 0.36, 72, marker).View().
		Apply(charts.XCategories(galleryHealthHours())).
		Apply(charts.YScale(&charts.NumericDomain{Lower: 40, Upper: 190}, charts.ScaleLinear)).
		Apply(charts.XCategoryTicks()).
		Apply(charts.YFormattedGridStride(25, func(v float64) string { return fmt.Sprintf("%.0f bpm", v) })).
		Apply(charts.XAxisLabel("time of day")).
		Apply(charts.YAxisLabel("heart rate", charts.AxisLabelSpacing(4))).
		Apply(charts.SeriesColors([]charts.ChartSeriesColor{
			{Name: "Today", Color: ui.ColorRGB(0.95, 0.26, 0.24)},
			{Name: "7d avg", Color: ui.ColorRGB(0.54, 0.59, 0.68)},
		})).
		Apply(charts.SeriesSymbols([]charts.ChartSeriesSymbol{
			{Name: "Today", Symbol: charts.ChartSymbolCircle},
			{Name: "7d avg", Symbol: charts.ChartSymbolDiamond},
		})).
		Apply(charts.TopLegend(8))
	return showcasePlotChromeLeading(chart, "min – mean – max bpm")
}

func galleryStorageCard() showcaseCard {
	return showcaseCard{
		title:    galleryStorageTitle,
		summary:  galleryStorageSummary,
		features: galleryStorageFeatures,
		chart:    galleryStorageChart(),
		width:    chartWidth,
		height:   galleryDonutHeight,
	}
}

func galleryStorageChart() ui.View {
	items := galleryStorageData()
	sectors := make([]charts.ChartSector, 0, len(items))
	var usedGB float64
	for _, item := range items {
		usedGB += item.GB
		sectors = append(sectors, charts.ChartSector{
			Name:  item.Name,
			Value: item.GB,
			Color: ui.ColorRGB(item.Color[0], item.Color[1], item.Color[2]),
		})
	}
	chart := charts.SectorChart("Storage", "Category", sectors, charts.SectorChartOptions{
		InnerRadius:  0.62,
		AngularInset: 2.5,
		CornerRadius: 6,
		Shadow:       &charts.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.14), Radius: 5, Y: 2},
	}).View().Apply(charts.TrailingLegend(10))

	centerReadout := ui.VStack(
		ui.Text(fmt.Sprintf("%.0f GB", usedGB)).Font(ui.FontTitle3).FontWeight(ui.WeightBold).MonospacedDigit().
			ForegroundStyle(ui.ColorRGB(0.08, 0.11, 0.16)),
		ui.Text("of 256 GB").Font(ui.FontCaption2).FontWeight(ui.WeightMedium).
			ForegroundStyle(ui.ColorRGB(0.32, 0.36, 0.44)),
	).Spacing(2)

	return chart.Apply(charts.PlotStyle(func(plot ui.View) ui.View {
		badge := showcasePill("SectorMark donut")
		chrome := ui.VStack(ui.HStack(ui.Spacer(), badge), ui.Spacer()).Padding(8).FillSize()
		return plot.
			Padding(8).
			BackgroundColor(ui.ColorRGBA(0.07, 0.09, 0.12, 0.16)).
			Border(ui.ColorRGBA(0.88, 0.90, 0.94, 0.16), 1).
			Background(ui.ColorRGB(0.12, 0.15, 0.18).View().Opacity(0.09)).
			Overlay(centerReadout).
			Overlay(chrome)
	}))
}
