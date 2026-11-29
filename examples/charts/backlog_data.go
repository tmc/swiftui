//go:build darwin && arm64

package main

const (
	backlogTitle    = "Queue Backlog Under Burst Load"
	backlogSummary  = "Queue backlog rides a power-scale axis so burst growth stays readable without flattening early movement."
	backlogFeatures = "Integer plottables, PointMark, LineMark, RuleMark, ScaleTypePower, desired-count and minimum-stride axes."
)

type backlogPoint struct {
	Load    int
	Backlog float64
}

func backlogData() []backlogPoint {
	return []backlogPoint{
		{Load: 1, Backlog: 14},
		{Load: 2, Backlog: 27},
		{Load: 3, Backlog: 46},
		{Load: 4, Backlog: 74},
		{Load: 5, Backlog: 113},
		{Load: 6, Backlog: 164},
		{Load: 7, Backlog: 211},
		{Load: 8, Backlog: 238},
	}
}
