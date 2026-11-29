//go:build darwin && arm64

// Command charts showcases native Go bindings for Swift Charts and Charts 3D.
package main

import (
	"flag"
	"log"

	ui "github.com/tmc/swiftui"
)

type cliFlags struct {
	renderSector     string
	renderTraining   string
	renderThroughput string
	renderRegional   string
	renderComposable string
	render3D         string
	renderGallery    string
	training         bool
	throughput       bool
	regional         bool
	composable       bool
	show3D           bool
	gallery          bool
	highlights       bool
}

type launchMode int

const (
	launchShell launchMode = iota
	launchCard
	launchRenderPNG
	launchRenderGallery
)

const (
	tabHighlights = 0
	tab3D         = 3
	tabGallery    = 4
)

type launchTarget struct {
	mode       launchMode
	initialTab int
	cardName   string
	renderPath string
	is3D       bool
}

func resolveLaunch(f cliFlags) launchTarget {
	switch {
	case f.renderGallery != "":
		return launchTarget{mode: launchRenderGallery, renderPath: f.renderGallery}
	case f.render3D != "":
		return launchTarget{mode: launchRenderPNG, cardName: "3d", renderPath: f.render3D, is3D: true}
	case f.renderComposable != "":
		return launchTarget{mode: launchRenderPNG, cardName: "composable", renderPath: f.renderComposable}
	case f.renderRegional != "":
		return launchTarget{mode: launchRenderPNG, cardName: "regional", renderPath: f.renderRegional}
	case f.renderThroughput != "":
		return launchTarget{mode: launchRenderPNG, cardName: "throughput", renderPath: f.renderThroughput}
	case f.renderTraining != "":
		return launchTarget{mode: launchRenderPNG, cardName: "training", renderPath: f.renderTraining}
	case f.renderSector != "":
		return launchTarget{mode: launchRenderPNG, cardName: "sector-raster", renderPath: f.renderSector}
	case f.gallery:
		return launchTarget{mode: launchShell, initialTab: tabGallery}
	case f.show3D:
		return launchTarget{mode: launchShell, initialTab: tab3D, is3D: true}
	case f.composable:
		return launchTarget{mode: launchCard, cardName: "composable"}
	case f.regional:
		return launchTarget{mode: launchCard, cardName: "regional"}
	case f.throughput:
		return launchTarget{mode: launchCard, cardName: "throughput"}
	case f.training:
		return launchTarget{mode: launchCard, cardName: "training"}
	default:
		return launchTarget{mode: launchShell, initialTab: tabHighlights}
	}
}

func cardForName(name string) showcaseCard {
	switch name {
	case "sector-raster":
		// Keep the historical standalone sector raster palette.
		return tokenShareWorkloadCard(tokenWorkloadsWithRetrievalBlue(.84))
	case "3d":
		return lossSurface3DCard()
	case "composable":
		return composableSectorCard()
	case "regional":
		return regionalErrorsCard()
	case "throughput":
		return trainingThroughputCard()
	case "training":
		return trainingLossCard()
	default:
		return tokenShareCard()
	}
}

func main() {
	var f cliFlags
	flag.StringVar(&f.renderSector, "render-sector", "", "render the Token Share chart to a PNG and exit")
	flag.StringVar(&f.renderTraining, "render-training", "", "render the Training Loss chart to a PNG and exit")
	flag.BoolVar(&f.training, "training", false, "show the Training Loss Rollup card")
	flag.BoolVar(&f.throughput, "throughput", false, "show the Training Throughput And Deploy Gate card")
	flag.StringVar(&f.renderThroughput, "render-throughput", "", "render the Training Throughput chart to a PNG and exit")
	flag.BoolVar(&f.regional, "regional", false, "show the Regional Error Hotspots card")
	flag.StringVar(&f.renderRegional, "render-regional", "", "render the Regional Error Hotspots chart to a PNG and exit")
	flag.BoolVar(&f.composable, "composable", false, "show the Composable Sector Marks card")
	flag.StringVar(&f.renderComposable, "render-composable", "", "render the Composable Sector Marks chart to a PNG and exit")
	flag.BoolVar(&f.show3D, "3d", false, "show the Showcase tabs, starting at 3D")
	flag.StringVar(&f.render3D, "render-3d", "", "render the 3D Loss Surface chart to a PNG and exit (note: ImageRenderer renders a placeholder for Metal-backed Chart3D; use -3d for live rendering)")
	flag.BoolVar(&f.gallery, "gallery", false, "show the Showcase tabs, starting at Gallery")
	flag.StringVar(&f.renderGallery, "render-gallery", "", "render all Gallery charts as PNGs into the given directory and exit")
	flag.BoolVar(&f.highlights, "highlights", false, "show the Showcase tabs, starting at Highlights")
	flag.Parse()

	target := resolveLaunch(f)
	ui.Main(func() {
		switch target.mode {
		case launchRenderGallery:
			if err := renderGalleryPNGs(target.renderPath); err != nil {
				log.Fatal(err)
			}
			return
		case launchRenderPNG:
			card := cardForName(target.cardName)
			if target.is3D {
				log.Printf("note: SwiftUI ImageRenderer (RenderPNG) renders an offscreen placeholder for Metal-backed Chart3D; run with -3d to view live Metal rendering")
			}
			if err := ui.RenderPNG(target.renderPath, card.chart, card.width, card.height, 1); err != nil {
				log.Fatal(err)
			}
			return
		case launchCard:
			card := cardForName(target.cardName)
			width, height := 920.0, card.height+192
			if err := ui.RunWindow("Charts Showcase — "+card.title, width, height, func() ui.Viewable { return card.view() }); err != nil {
				log.Fatal(err)
			}
		default:
			shell := showcaseShell(target.initialTab)
			if err := ui.RunWindow("Charts Showcase", windowWidth, windowHeight, func() ui.Viewable { return shell }); err != nil {
				log.Fatal(err)
			}
		}
	})
}
