//go:build darwin && arm64

package main

const (
	highlightsCoverage          = "Coverage In This Screen"
	highlightsTitle             = "Highlights"
	highlightsSummary           = "Chart-first native Swift Charts demos for ML training, benchmarking, evaluation, and SRE reviews."
	highlightsFeatured          = "Featured Views"
	highlightsFeaturedSummary   = "The strongest product-style examples sit first so the package reads like a real dashboard surface, not an API checklist."
	highlightsFoundation        = "Foundation"
	highlightsFoundationSummary = "Compact cards keep the basics visible without crowding out the stronger mixed and time-series examples."

	regionalErrorsTitle    = "Regional Error Hotspots"
	regionalErrorsSummary  = "Grouped category/value bars show where service errors are accumulating, with explicit category order and compact axis formatting."
	regionalErrorsFeatures = "BarMark, string categories, ForegroundStyleBy, CornerRadius, explicit axis values, CompactFormat."
)

type regionError struct {
	Region string
	Errors int
}

func regionalErrorData() []regionError {
	return []regionError{
		{Region: "us-east", Errors: 184},
		{Region: "us-west", Errors: 127},
		{Region: "eu-west", Errors: 96},
		{Region: "ap-south", Errors: 74},
	}
}

const (
	windowWidth  = 960
	windowHeight = 980
	chartWidth   = 760
	tallChart    = 240
	shortChart   = 168
)

func highlightsBadges() []string {
	return []string{"marks", "axes", "scales", "legends", "annotations", "scroll"}
}

func highlightsCoverageLines() []string {
	return []string{
		"Core marks: bar, line, area, point, rule, sector, mixed composition.",
		"Plottables: strings, integers, floats, dates.",
		"Chart-wide features: legends, plot chrome, axis labels, scroll position, visible domain length.",
	}
}
