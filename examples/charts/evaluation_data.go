//go:build darwin && arm64

package main

const (
	evaluationCardTitle    = "Model Evaluation Across Tasks"
	evaluationCardSummary  = "Grouped bars compare models across benchmark tasks with styled legends, ordered axes, and intentional percent formatting."
	evaluationCardFeatures = "BarMark, ForegroundStyleScale, category scales, legend configuration, plot border, AxisValueLabels."
)

type evalScore struct {
	Task  string
	Model string
	Score float64
}

func evaluationData() []evalScore {
	return []evalScore{
		{Task: "MMLU", Model: "Nova-2", Score: 83.2},
		{Task: "MMLU", Model: "Atlas-XL", Score: 79.1},
		{Task: "MMLU", Model: "Base", Score: 72.8},
		{Task: "GSM8K", Model: "Nova-2", Score: 91.4},
		{Task: "GSM8K", Model: "Atlas-XL", Score: 88.2},
		{Task: "GSM8K", Model: "Base", Score: 76.9},
		{Task: "HumanEval", Model: "Nova-2", Score: 81.0},
		{Task: "HumanEval", Model: "Atlas-XL", Score: 78.6},
		{Task: "HumanEval", Model: "Base", Score: 67.5},
		{Task: "DROP", Model: "Nova-2", Score: 72.5},
		{Task: "DROP", Model: "Atlas-XL", Score: 70.9},
		{Task: "DROP", Model: "Base", Score: 61.4},
		{Task: "GPQA", Model: "Nova-2", Score: 61.8},
		{Task: "GPQA", Model: "Atlas-XL", Score: 59.7},
		{Task: "GPQA", Model: "Base", Score: 48.6},
	}
}
