//go:build darwin && arm64

package main

const (
	latencyEnvelopeTitle    = "Latency Envelope By Service"
	latencyEnvelopeSummary  = "Native box plots summarize spread per service with a reference line for the p95 SLO."
	latencyEnvelopeFeatures = "BoxPlotMark, quartiles, category y-axis, DurationFormat, ReferenceLineX."
)

type latencySpread struct {
	Service                  string
	Min, Q1, Median, Q3, Max float64
}

func latencyEnvelopeData() []latencySpread {
	return []latencySpread{
		{Service: "router", Min: 28, Q1: 41, Median: 57, Q3: 78, Max: 119},
		{Service: "decoder", Min: 34, Q1: 62, Median: 88, Q3: 131, Max: 192},
		{Service: "retrieval", Min: 22, Q1: 31, Median: 49, Q3: 73, Max: 118},
		{Service: "reranker", Min: 41, Q1: 78, Median: 109, Q3: 151, Max: 234},
	}
}
