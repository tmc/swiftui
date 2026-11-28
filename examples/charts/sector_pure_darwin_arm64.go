//go:build darwin && arm64

// Command charts showcases generated Go bindings for stock Swift Charts.
package main

import (
	"flag"
	"log"

	ui "github.com/tmc/swiftui"
	"github.com/tmc/swiftui/charts"
)

func main() {
	output := flag.String("render-sector", "", "render the Token Share chart to a PNG and exit")
	trainOutput := flag.String("render-training", "", "render the Training Loss chart to a PNG and exit")
	training := flag.Bool("training", false, "show the Training Loss Rollup card")
	mixed := flag.Bool("throughput", false, "show the Training Throughput And Deploy Gate card")
	mixedOutput := flag.String("render-throughput", "", "render the Training Throughput chart to a PNG and exit")
	regional := flag.Bool("regional", false, "show the Regional Error Hotspots card")
	regionalOutput := flag.String("render-regional", "", "render the Regional Error Hotspots chart to a PNG and exit")
	highlights := flag.Bool("highlights", false, "show the native Showcase tabs, starting at Highlights")
	flag.Parse()
	ui.Main(func() {
		card := tokenShareCard()
		renderPath := *output
		if renderPath != "" {
			// Keep the historical standalone sector raster palette.
			card = tokenShareWorkloadCard(tokenWorkloadsWithRetrievalBlue(.84))
		}
		switch {
		case *regionalOutput != "" || (*regional && *mixedOutput == "" && *trainOutput == "" && renderPath == ""):
			card = regionalErrorsCard()
			renderPath = *regionalOutput
		case *mixedOutput != "" || (*mixed && *trainOutput == "" && renderPath == ""):
			card = trainingThroughputCard()
			renderPath = *mixedOutput
		case *trainOutput != "" || (*training && renderPath == ""):
			card = trainingLossCard()
			renderPath = *trainOutput
		}
		if renderPath != "" {
			if err := ui.RenderPNG(renderPath, card.chart, card.width, card.height, 1); err != nil {
				log.Fatal(err)
			}
			return
		}
		width, height := 920.0, card.height+192
		render := func() ui.Viewable { return card.view() }
		if *highlights || (!*training && !*mixed && !*regional) {
			width, height = windowWidth, windowHeight
			shell := showcaseStockShell()
			render = func() ui.Viewable { return shell }
		}
		if err := ui.RunWindow("Charts Showcase", width, height, render); err != nil {
			log.Fatal(err)
		}
	})
}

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
	return showcaseCard{trainingLossTitle, trainingLossSummary, trainingLossFeatures, trainingLossStockChart(trainingLossScrollStart), trainingLossWidth, trainingLossHeight}
}

func tokenShareChart(items []sectorShare) ui.View {
	sectors := make([]charts.ChartSector, 0, len(items))
	for _, item := range items {
		sector := charts.ChartSector{
			Name: item.Label, Value: item.Value, Color: ui.ColorRGB(item.Color[0], item.Color[1], item.Color[2]),
		}
		if item.Label == "training" {
			note := ui.Text("46% training").Font(ui.FontCaption2).ForegroundStyleNamed("secondary").Padding(6).
				BackgroundRoundedRect(ui.ColorRGBA(0.09, 0.12, 0.16, 0.94), 8).
				Border(ui.ColorRGBA(0.83, 0.86, 0.91, 0.14), 1)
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

func showcasePlotChrome(chart ui.View, label string) ui.View {
	return chart.Apply(charts.PlotStyle(func(plot ui.View) ui.View {
		badge := ui.Text(label).Font(ui.FontCaption2).ForegroundStyleNamed("secondary").Padding(6).
			BackgroundRoundedRect(ui.ColorRGBA(0.10, 0.13, 0.18, 0.86), 8)
		overlay := ui.VStack(ui.HStack(ui.Spacer(), badge), ui.Spacer()).FillSize()
		return plot.BackgroundColor(ui.ColorRGBA(0.07, 0.09, 0.12, 0.16)).
			Border(ui.ColorRGBA(0.88, 0.90, 0.94, 0.16), 1).
			Background(ui.ColorRGB(0.12, 0.15, 0.18).View().Opacity(0.09)).
			Overlay(overlay)
	}))
}
