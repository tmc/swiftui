//go:build darwin && arm64

package main

const (
	benchstatTitle    = "Benchstat Comparison"
	benchstatSummary  = "Grouped bars compare old and new runs, the interval view adds uncertainty bands, and the delta strip isolates regressions and wins."
	benchstatFeatures = "Grouped BarMark, PositionBy, ErrorBarMark, PointMark, symmetric-log."
)

type benchCase struct {
	Name string
	Old  int
	New  int
}

type benchInterval struct {
	Name string
	Run  string
	Mean float64
	Low  float64
	High float64
}

func benchstatRuns() []benchCase {
	return []benchCase{
		{Name: "router", Old: 248, New: 169},
		{Name: "decoder", Old: 181, New: 154},
		{Name: "kv-cache", Old: 138, New: 104},
		{Name: "tokenize", Old: 91, New: 97},
	}
}

func benchstatIntervals() []benchInterval {
	return []benchInterval{
		{Name: "router", Run: "old", Mean: 248, Low: 238, High: 259},
		{Name: "router", Run: "new", Mean: 169, Low: 162, High: 176},
		{Name: "decoder", Run: "old", Mean: 181, Low: 174, High: 188},
		{Name: "decoder", Run: "new", Mean: 154, Low: 149, High: 159},
		{Name: "kv-cache", Run: "old", Mean: 138, Low: 132, High: 144},
		{Name: "kv-cache", Run: "new", Mean: 104, Low: 100, High: 109},
		{Name: "tokenize", Run: "old", Mean: 91, Low: 87, High: 95},
		{Name: "tokenize", Run: "new", Mean: 97, Low: 92, High: 102},
	}
}
