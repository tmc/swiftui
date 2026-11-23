//go:build darwin

package main

const (
	tokenShareTitle    = "Token Share By Workload"
	tokenShareSummary  = "Sector marks summarize how training, serving, and evaluation tokens are distributed across the stack."
	tokenShareFeatures = "SectorMark, ForegroundStyleScale, AngularInset, CornerRadius, Annotation, legend placement."
	tokenShareWidth    = 760
	tokenShareHeight   = 168
)

type sectorShare struct {
	Label string
	Value float64
	Color [3]float64
}

func tokenWorkloads() []sectorShare { return tokenWorkloadsWithRetrievalBlue(.84) }

func tokenWorkloadsWithRetrievalBlue(blue float64) []sectorShare {
	return []sectorShare{
		{Label: "training", Value: 46, Color: [3]float64{0.23, 0.46, 0.94}},
		{Label: "serving", Value: 28, Color: [3]float64{0.13, 0.63, 0.57}},
		{Label: "evaluation", Value: 14, Color: [3]float64{0.92, 0.62, 0.21}},
		{Label: "retrieval", Value: 7, Color: [3]float64{0.55, 0.40, blue}},
		{Label: "cache", Value: 5, Color: [3]float64{0.69, 0.73, 0.79}},
	}
}
