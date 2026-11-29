//go:build darwin && arm64

package main

import (
	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

const showcaseRetrievalBlue = .86

type showcaseCard struct {
	title, summary, features string
	chart                    ui.View
	width, height            float64
}

func (c showcaseCard) view() ui.View {
	return c.contents(false).Padding(14)
}

func (c showcaseCard) contents(featured bool, footer ...ui.Viewable) ui.View {
	spacing, padding := 10.0, 12.0
	if featured {
		spacing, padding = 12, 14
	}
	items := []ui.Viewable{
		ui.HStack(ui.Text(c.summary).Font(ui.FontCallout).ForegroundStyleNamed("secondary").LineLimit(0), ui.Spacer()),
		c.chart.FrameSize(c.width, c.height),
	}
	items = append(items, footer...)
	items = append(items, ui.HStack(ui.Text(c.features).Font(ui.FontCaption2).ForegroundStyleNamed("tertiary").LineLimit(0), ui.Spacer()))
	return ui.GroupBox(c.title, ui.VStack(items...).Spacing(spacing).Padding(padding)).FillWidth()
}

func tokenShareCard() showcaseCard {
	return tokenShareWorkloadCard(tokenWorkloadsWithRetrievalBlue(showcaseRetrievalBlue))
}

func tokenShareWorkloadCard(items []sectorShare) showcaseCard {
	return showcaseCard{tokenShareTitle, tokenShareSummary, tokenShareFeatures, tokenShareChart(items), tokenShareWidth, tokenShareHeight}
}

func trainingLossCard() showcaseCard {
	return showcaseCard{trainingLossTitle, trainingLossSummary, trainingLossFeatures, trainingLossChart(trainingLossScrollStart), trainingLossWidth, trainingLossHeight}
}

func tokenShareChart(items []sectorShare) ui.View {
	sectors := make([]charts.ChartSector, 0, len(items))
	for _, item := range items {
		sector := charts.ChartSector{
			Name: item.Label, Value: item.Value, Color: ui.ColorRGB(item.Color[0], item.Color[1], item.Color[2]),
		}
		if item.Label == "training" {
			note := showcasePill("46% training")
			sector.Annotation = &note
		}
		sectors = append(sectors, sector)
	}
	chart := charts.SectorChart("Tokens", "Workload", sectors, charts.SectorChartOptions{
		InnerRadius: 0.55, AngularInset: 2, CornerRadius: 5,
		Shadow: &charts.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.10), Radius: 4, Y: 2},
	}).View().Apply(charts.TrailingLegend(8))
	return showcasePlotChrome(chart, "sector marks")
}

func composableSectorCard() showcaseCard {
	return showcaseCard{
		title:    "Composable Sector Marks",
		summary:  "Builds a donut chart directly from composable charts.Chart and SectorMark modifiers without a monolithic chart helper.",
		features: "charts.Chart, SectorMark, Value, MarkDimensionRatio/Inset, ForegroundStyleBy, Offset, Opacity, Shadow, ZIndex.",
		chart:    composableSectorChart(),
		width:    chartWidth,
		height:   shortChart,
	}
}

func composableSectorChart() ui.View {
	chart := charts.Chart(
		charts.SectorMark(
			charts.Value("Share", 48),
			charts.MarkDimensionRatio(0.55),
			charts.MarkDimensionAutomatic(),
			2,
		).ForegroundStyleBy("Stage", "Pretrain").Opacity(0.95).ZIndex(2),
		charts.SectorMark(
			charts.Value("Share", 27),
			charts.MarkDimensionRatio(0.55),
			charts.MarkDimensionInset(3),
			2,
		).ForegroundStyleBy("Stage", "Post-train").Offset(2, -1).Shadow(charts.ChartMarkShadow{
			Color:  ui.ColorRGBA(0, 0, 0, 0.16),
			Radius: 4,
			Y:      2,
		}),
		charts.SectorMark(
			charts.Value("Share", 15),
			charts.MarkDimensionRatio(0.55),
			charts.MarkDimensionAutomatic(),
			2,
		).ForegroundStyleBy("Stage", "Eval"),
		charts.SectorMark(
			charts.Value("Share", 10),
			charts.MarkDimensionRatio(0.55),
			charts.MarkDimensionAutomatic(),
			2,
		).ForegroundStyleBy("Stage", "Serving"),
	).View().Apply(charts.TrailingLegend(8))
	return showcasePlotChrome(chart, "composable Chart + SectorMark")
}

func showcasePill(label string) ui.View {
	return ui.Text(label).
		Font(ui.FontCaption2).
		FontWeight(ui.WeightMedium).
		ForegroundStyle(ui.ColorRGB(0.95, 0.97, 1.0)).
		Padding(6).
		BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.17, 0.92), 8).
		Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.22), 1)
}

func showcasePlotChrome(chart ui.View, label string) ui.View {
	return showcasePlotChromeAligned(chart, label, true)
}

func showcasePlotChromeLeading(chart ui.View, label string) ui.View {
	return showcasePlotChromeAligned(chart, label, false)
}

func showcasePlotChromeAligned(chart ui.View, label string, trailing bool) ui.View {
	return chart.Apply(charts.PlotStyle(func(plot ui.View) ui.View {
		badge := showcasePill(label)
		var row ui.Viewable
		if trailing {
			row = ui.HStack(ui.Spacer(), badge)
		} else {
			row = ui.HStack(badge, ui.Spacer())
		}
		overlay := ui.VStack(row, ui.Spacer()).Padding(8).FillSize()
		return plot.BackgroundColor(ui.ColorRGBA(0.07, 0.09, 0.12, 0.16)).
			Border(ui.ColorRGBA(0.88, 0.90, 0.94, 0.16), 1).
			Background(ui.ColorRGB(0.12, 0.15, 0.18).View().Opacity(0.09)).
			Overlay(overlay)
	}))
}
