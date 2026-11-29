//go:build darwin && arm64

package main

const (
	latencyDistributionTitle    = "Latency Distribution Summary"
	latencyDistributionSummary  = "Pre-bucketed bars model a histogram-like latency distribution while native reference lines call out p50, p95, and p99 cut points."
	latencyDistributionFeatures = "BarMark, RuleMark, string buckets, square-root scale, AxisValueLabels, Annotation."
)

type bucketCount struct {
	Label string
	Count int
}

func latencyDistributionData() []bucketCount {
	return []bucketCount{
		{Label: "0-25", Count: 880},
		{Label: "25-50", Count: 610},
		{Label: "50-75", Count: 390},
		{Label: "75-100", Count: 260},
		{Label: "100-150", Count: 170},
		{Label: "150-200", Count: 94},
		{Label: "200-300", Count: 46},
		{Label: "300+", Count: 18},
	}
}
