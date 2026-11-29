//go:build darwin && arm64

package main

import "time"

const (
	trainingLossTitle          = "Training Loss Rollup"
	trainingLossSummary        = "Training and validation loss stay on one date-based review chart with an area envelope, scoped visible domain, and highlighted validation endpoint."
	trainingLossFeatures       = "AreaMark, LineMark, PointMark, date scales, interpolation, scroll position, annotations."
	trainingLossScrollStart    = 35 * time.Minute
	trainingLossVisibleSeconds = 55 * 60
)

type lossPoint struct {
	At    time.Time
	Train float64
	Valid float64
}

func trainingLossData() (time.Time, []lossPoint) {
	start := time.Date(2026, time.March, 16, 8, 0, 0, 0, time.Local)
	data := []lossPoint{
		{At: start.Add(0 * time.Minute), Train: 2.28, Valid: 2.42},
		{At: start.Add(10 * time.Minute), Train: 2.04, Valid: 2.17},
		{At: start.Add(20 * time.Minute), Train: 1.81, Valid: 1.93},
		{At: start.Add(30 * time.Minute), Train: 1.63, Valid: 1.71},
		{At: start.Add(40 * time.Minute), Train: 1.49, Valid: 1.56},
		{At: start.Add(50 * time.Minute), Train: 1.34, Valid: 1.42},
		{At: start.Add(60 * time.Minute), Train: 1.21, Valid: 1.29},
		{At: start.Add(70 * time.Minute), Train: 1.10, Valid: 1.17},
		{At: start.Add(80 * time.Minute), Train: 0.99, Valid: 1.08},
		{At: start.Add(90 * time.Minute), Train: 0.91, Valid: 0.98},
		{At: start.Add(100 * time.Minute), Train: 0.83, Valid: 0.92},
		{At: start.Add(110 * time.Minute), Train: 0.76, Valid: 0.86},
		{At: start.Add(120 * time.Minute), Train: 0.71, Valid: 0.81},
	}
	return start, data
}

const (
	trainingThroughputTitle    = "Training Throughput And Deploy Gate"
	trainingThroughputSummary  = "Mixed marks compose throughput bars, smoothed loss, and a labeled threshold line on one review card."
	trainingThroughputFeatures = "BarMark, LineMark, PointMark, RuleMark, interpolation, plot overlay hooks."
)

type throughputPoint struct {
	Stage      string
	Throughput float64
	LossX100   float64
}

func trainingThroughputData() []throughputPoint {
	return []throughputPoint{
		{Stage: "960", Throughput: 122, LossX100: 94},
		{Stage: "1080", Throughput: 129, LossX100: 83},
		{Stage: "1200", Throughput: 133, LossX100: 76},
		{Stage: "1320", Throughput: 139, LossX100: 69},
		{Stage: "1440", Throughput: 146, LossX100: 61},
		{Stage: "1560", Throughput: 151, LossX100: 55},
	}
}
