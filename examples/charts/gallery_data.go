//go:build darwin && arm64

package main

import "time"

const (
	galleryTitle   = "Gallery"
	gallerySummary = "Iconic Swift Charts patterns inspired by Apple Weather, Stocks, Health, and iOS Storage (WWDC22–WWDC25)."

	galleryWeatherTitle    = "Apple Weather — 7-Day Temperature Range"
	galleryWeatherSummary  = "Horizontal rounded range bars show each day's low-to-high forecast against a 64°F seasonal normal rule."
	galleryWeatherFeatures = "GroupedCategoryIntervalChartWithOptions, RangeCornerRadius, ChartVerticalReference, ChartIntervalAnnotation, XNumericAxis, YDomain."

	galleryStocksTitle    = "Apple Stocks — Intraday AAPL Trend"
	galleryStocksSummary  = "Intraday price curve with translucent area fill, previous-close dashed RuleMark, and closing price callout."
	galleryStocksFeatures = "DateSeriesChart, DateAreaMark, DateLineMark, DateHorizontalRuleMark, DatePointMark, XHourMinuteAxis, YFormattedGridStride."

	galleryHealthTitle    = "Apple Health — Daily Heart Rate Range"
	galleryHealthSummary  = "Vertical min–mean–max intervals compare today's heart rate zones against a 7-day baseline across the day."
	galleryHealthFeatures = "CategoryUncertaintyChart, custom circular marker, YFormattedGridStride, SeriesColors, SeriesSymbols, TopLegend."

	galleryStorageTitle    = "iOS Storage — SectorMark Donut"
	galleryStorageSummary  = "Proportional storage breakdown using rounded SectorMark wedges with a centered capacity callout inside the donut."
	galleryStorageFeatures = "SectorChart, InnerRadius, AngularInset, CornerRadius, Shadow, PlotStyle center overlay, TrailingLegend."

	galleryDonutHeight = 220
)

type weatherDay struct {
	Day      string
	Low      float64
	High     float64
	Mid      float64
	Band     string
	HighNote string
	LowNote  string
}

func galleryWeatherData() []weatherDay {
	return []weatherDay{
		{Day: "Mon", Low: 51, High: 67, Mid: 59, Band: "Mild", LowNote: "51°", HighNote: "67°"},
		{Day: "Tue", Low: 53, High: 71, Mid: 62, Band: "Mild", LowNote: "53°", HighNote: "71°"},
		{Day: "Wed", Low: 56, High: 76, Mid: 66, Band: "Warm", LowNote: "56°", HighNote: "76°"},
		{Day: "Thu", Low: 58, High: 79, Mid: 69, Band: "Warm", LowNote: "58°", HighNote: "79°"},
		{Day: "Fri", Low: 54, High: 72, Mid: 63, Band: "Mild", LowNote: "54°", HighNote: "72°"},
		{Day: "Sat", Low: 49, High: 63, Mid: 56, Band: "Cool", LowNote: "49°", HighNote: "63°"},
		{Day: "Sun", Low: 48, High: 65, Mid: 57, Band: "Cool", LowNote: "48°", HighNote: "65°"},
	}
}

type stockTick struct {
	At    time.Time
	Price float64
}

const galleryStocksPrevClose = 224.80

func galleryStocksData() (time.Time, []stockTick) {
	open := time.Date(2026, 11, 27, 9, 30, 0, 0, time.Local)
	prices := []float64{
		225.10, 224.65, 225.30, 226.05, 225.80,
		226.40, 226.95, 226.60, 227.20, 227.85,
		227.45, 227.10, 227.65, 228.10, 227.90,
		228.35, 228.80, 228.50, 228.95, 229.30,
		228.85, 229.15, 229.60, 229.25, 229.50,
		229.20, 229.40,
	}
	ticks := make([]stockTick, len(prices))
	for i, p := range prices {
		ticks[i] = stockTick{
			At:    open.Add(time.Duration(i*15) * time.Minute),
			Price: p,
		}
	}
	return open, ticks
}

type heartRateSlot struct {
	Hour   string
	Series string
	Low    float64
	Mean   float64
	High   float64
}

func galleryHealthHours() []string {
	return []string{"6a", "9a", "12p", "3p", "6p", "9p", "12a"}
}

func galleryHealthData() []heartRateSlot {
	return []heartRateSlot{
		{Hour: "6a", Series: "Today", Low: 54, Mean: 61, High: 72},
		{Hour: "6a", Series: "7d avg", Low: 52, Mean: 59, High: 68},
		{Hour: "9a", Series: "Today", Low: 64, Mean: 78, High: 94},
		{Hour: "9a", Series: "7d avg", Low: 62, Mean: 75, High: 89},
		{Hour: "12p", Series: "Today", Low: 68, Mean: 82, High: 102},
		{Hour: "12p", Series: "7d avg", Low: 66, Mean: 80, High: 96},
		{Hour: "3p", Series: "Today", Low: 65, Mean: 76, High: 92},
		{Hour: "3p", Series: "7d avg", Low: 64, Mean: 74, High: 88},
		{Hour: "6p", Series: "Today", Low: 96, Mean: 132, High: 154},
		{Hour: "6p", Series: "7d avg", Low: 88, Mean: 118, High: 142},
		{Hour: "9p", Series: "Today", Low: 60, Mean: 69, High: 82},
		{Hour: "9p", Series: "7d avg", Low: 58, Mean: 67, High: 79},
		{Hour: "12a", Series: "Today", Low: 51, Mean: 56, High: 63},
		{Hour: "12a", Series: "7d avg", Low: 50, Mean: 55, High: 62},
	}
}

type storageSlice struct {
	Name  string
	GB    float64
	Color [3]float64
}

func galleryStorageData() []storageSlice {
	return []storageSlice{
		{Name: "Photos (68 GB)", GB: 68, Color: [3]float64{0.18, 0.56, 0.96}},
		{Name: "Apps (54 GB)", GB: 54, Color: [3]float64{0.37, 0.36, 0.90}},
		{Name: "Media (32 GB)", GB: 32, Color: [3]float64{0.96, 0.55, 0.16}},
		{Name: "Messages (18 GB)", GB: 18, Color: [3]float64{0.20, 0.78, 0.35}},
		{Name: "System (14 GB)", GB: 14, Color: [3]float64{0.56, 0.60, 0.67}},
	}
}

func galleryBadges() []string {
	return []string{"Apple Weather", "Apple Stocks", "Apple Health", "iOS Storage", "SectorMark", "DateSeries"}
}

func galleryCoverageLines() []string {
	return []string{
		"Apple Weather: horizontal range capsules, dashed seasonal normal rule, and per-day high/low annotations.",
		"Apple Stocks: intraday DateAreaMark + DateLineMark, previous-close RuleMark, and closing price pill.",
		"Apple Health: paired min–mean–max uncertainty intervals with custom circular markers and peak bpm callout.",
		"iOS Storage: rounded SectorMark donut with PlotStyle center capacity readout and trailing legend.",
	}
}
