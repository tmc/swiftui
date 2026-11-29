//go:build darwin && arm64

package main

import "math"

const (
	operationsLatencyTitle   = "Latency Reviews"
	operationsLatencySummary = "Latency percentiles and service spread are presented as first-class operational views instead of generic chart samples."
	researchTitle            = "Research"
	researchSummary          = "Benchmarking and evaluation views that feel at home in model-review and experiment-analysis workflows."
	evaluationTitle          = "Evaluation"
	evaluationSummary        = "Grouped comparisons and matrix views show how the bindings hold up under common model-evaluation presentation patterns."
	operationsTitle          = "Operations"
	operationsSummary        = "SRE-focused views for latency, capacity, thresholds, and error distribution, all kept native to Swift Charts."
	operationsCountsTitle    = "Counts And Capacity"
	operationsCountsSummary  = "Counts, percentiles, and queue growth demonstrate that the package supports common operational review patterns with readable scale choices."
	matrixTitle              = "Model Score Matrix"
	matrixSummary            = "Rectangle marks render a heatmap-like score matrix while deterministic numeric axes keep the native rendering crisp and predictable."
	matrixFeatures           = "RectangleMark, explicit numeric axes, Opacity, CornerRadius, Shadow, Annotation."
	matrixModelLegend        = "Model index: 1 Atlas-XL, 2 Nova-2, 3 Reasoner, 4 Fast-Base"
	matrixTaskLegend         = "Task index: 5 MMLU, 4 GPQA, 3 Code, 2 Retrieval, 1 Safety"
)

const (
	benchmarkingTitle   = "Benchmarking"
	benchmarkingSummary = "Explicit uncertainty and compact formatting make the research surface read like a benchstat review rather than a toy bar chart."
	screenCoverageTitle = "Coverage In This Screen"
)

func researchBadges() []string {
	return []string{"intervals", "benchmarks", "evaluation", "matrix", "formatting", "thresholds"}
}

func operationsBadges() []string {
	return []string{"latency", "slos", "distributions", "power scale", "reference lines", "box plots"}
}

func researchCoverageLines() []string {
	return []string{
		"Statistical review: grouped bars, error bars, grouped evaluations, matrix rectangles.",
		"Formatting: percent labels, suffix labels, legends, explicit axes.",
		"Scale coverage: category axes and symmetric-log response deltas.",
	}
}

func operationsCoverageLines() []string {
	return []string{
		"Operational scales: log, square-root, and power.",
		"Threshold tools: rule marks, reference lines, styled ticks and grid lines.",
		"Newer marks: box plots and distribution-oriented bars.",
	}
}

type matrixCell struct {
	Model string
	Task  string
	X     float64
	Y     float64
	Score float64
}

func scoreMatrixData() ([]matrixCell, matrixCell) {
	models := []string{"Atlas-XL", "Nova-2", "Reasoner", "Fast-Base"}
	tasks := []string{"MMLU", "GPQA", "Code", "Retrieval", "Safety"}
	scores := [][]float64{
		{79.1, 83.2, 81.7, 69.8},
		{59.7, 61.8, 63.9, 44.3},
		{78.6, 81.0, 74.2, 58.8},
		{72.1, 76.4, 68.9, 63.7},
		{74.8, 77.9, 70.4, 66.2},
	}
	cells := make([]matrixCell, 0, len(models)*len(tasks))
	var best matrixCell
	for y, task := range tasks {
		for x, model := range models {
			cell := matrixCell{Model: model, Task: task, X: float64(x + 1), Y: float64(len(tasks) - y), Score: scores[y][x]}
			if cell.Score > best.Score {
				best = cell
			}
			cells = append(cells, cell)
		}
	}
	return cells, best
}

func scoreColorComponents(score float64) (red, green, blue float64) {
	t := math.Max(0, math.Min(1, (score-40)/(90-40)))
	mix := func(a, b float64) float64 { return a + (b-a)*t }
	return mix(0.86, 0.23), mix(0.29, 0.71), mix(0.28, 0.37)
}
