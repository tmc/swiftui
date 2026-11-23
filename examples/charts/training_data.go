//go:build darwin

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
