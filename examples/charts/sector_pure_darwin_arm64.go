//go:build chartssectorpure

package main

import (
	"flag"
	"log"

	ui "github.com/tmc/swiftui/pure"
)

func main() {
	output := flag.String("render-sector", "", "render the Token Share chart to a PNG and exit")
	flag.Parse()
	ui.Main(func() {
		chart := tokenShareChart()
		if *output != "" {
			if err := ui.RenderPNG(*output, chart, tokenShareWidth, tokenShareHeight, 1); err != nil {
				log.Fatal(err)
			}
			return
		}
		if err := ui.RunWindow("Charts Showcase", 920, 360, func() ui.Viewable {
			return ui.GroupBox(tokenShareTitle, ui.VStack(
				ui.HStack(ui.Text(tokenShareSummary).Font(ui.FontCallout).SecondaryForegroundStyle(), ui.Spacer()),
				chart.FrameSize(tokenShareWidth, tokenShareHeight),
				ui.HStack(ui.Text(tokenShareFeatures).Font(ui.FontCaption2).SecondaryForegroundStyle(), ui.Spacer()),
			).Spacing(10).Padding(12)).MaxFrame(-1, 0).Padding(14)
		}); err != nil {
			log.Fatal(err)
		}
	})
}

func tokenShareChart() ui.View {
	items := tokenWorkloads()
	sectors := make([]ui.ChartSector, 0, len(items))
	for _, item := range items {
		sector := ui.ChartSector{
			Name: item.Label, Value: item.Value, Color: ui.ColorRGB(item.Color[0], item.Color[1], item.Color[2]),
		}
		if item.Label == "training" {
			note := ui.Text("46% training").Font(ui.FontCaption2).SecondaryForegroundStyle().Padding(6).
				BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
				Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
			sector.Annotation = &note
		}
		sectors = append(sectors, sector)
	}
	chart := ui.SectorChart("Tokens", "Workload", sectors, ui.SectorChartOptions{
		InnerRadius: 0.55, AngularInset: 2, CornerRadius: 5,
		Shadow: &ui.ChartMarkShadow{Color: ui.ColorRGBA(0, 0, 0, 0.10), Radius: 4, Y: 2},
	}).ChartTrailingLegend(8)
	return chart.ChartPlotStyle(func(plot ui.View) ui.View {
		badge := ui.Text("sector marks").Font(ui.FontCaption2).SecondaryForegroundStyle().Padding(6).
			BackgroundRoundedRect(ui.ColorRGBA(0.10, 0.13, 0.18, 0.86), 8)
		overlay := ui.VStack(ui.HStack(ui.Spacer(), badge), ui.Spacer()).MaxFrame(-1, -1)
		return plot.BackgroundColor(ui.ColorRGBA(0.07, 0.09, 0.12, 0.16)).
			Border(ui.ColorRGBA(0.88, 0.90, 0.94, 0.16), 1).
			Background(ui.ColorRGB(0.12, 0.15, 0.18).View().Opacity(0.09)).
			Overlay(overlay)
	})
}
