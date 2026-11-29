//go:build darwin && arm64

package main

import "time"

const (
	latencyPercentileTitle    = "Latency Percentile Review"
	latencyPercentileSummary  = "p50, p95, and p99 share one scrollable review chart with explicit SLO markers and scale-aware symbols that stay legible on dark plot chrome."
	latencyPercentileFeatures = "LineMark, PointMark, RuleMark, log scale, date axes, scroll position."
	latencyScrollStart        = 20 * time.Minute
	latencyVisible            = 30 * time.Minute
)

type latencyPoint struct {
	At  time.Time
	P50 float64
	P95 float64
	P99 float64
}

func latencyPercentileData() (time.Time, []latencyPoint) {
	start := time.Date(2026, time.March, 16, 10, 0, 0, 0, time.Local)
	data := []latencyPoint{
		{At: start.Add(0 * time.Minute), P50: 28, P95: 94, P99: 162},
		{At: start.Add(5 * time.Minute), P50: 29, P95: 98, P99: 174},
		{At: start.Add(10 * time.Minute), P50: 31, P95: 104, P99: 182},
		{At: start.Add(15 * time.Minute), P50: 32, P95: 110, P99: 191},
		{At: start.Add(20 * time.Minute), P50: 34, P95: 116, P99: 206},
		{At: start.Add(25 * time.Minute), P50: 35, P95: 124, P99: 228},
		{At: start.Add(30 * time.Minute), P50: 36, P95: 129, P99: 241},
		{At: start.Add(35 * time.Minute), P50: 38, P95: 137, P99: 258},
		{At: start.Add(40 * time.Minute), P50: 41, P95: 149, P99: 282},
		{At: start.Add(45 * time.Minute), P50: 40, P95: 143, P99: 264},
		{At: start.Add(50 * time.Minute), P50: 37, P95: 136, P99: 238},
		{At: start.Add(55 * time.Minute), P50: 35, P95: 130, P99: 216},
	}
	return start, data
}
