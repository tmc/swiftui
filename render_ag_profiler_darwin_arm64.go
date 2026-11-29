//go:build darwin && arm64 && !portableui

package swiftui

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
)

// GraphProfile reports AttributeGraph counters sampled across an offscreen
// render pass when [RenderOptions.ProfileGraph] is enabled.
type GraphProfile struct {
	Nodes         int64  `json:"nodes"`
	Updates       int64  `json:"updates"`
	Invalidations int64  `json:"invalidations"`
	BodyEvals     int64  `json:"body_evals"`
	StormDetected bool   `json:"storm_detected,omitempty"`
	Warning       string `json:"warning,omitempty"`
}

const (
	agCounterNodes        uint32 = 0
	agCounterTransactions uint32 = 1
	agCounterUpdates      uint32 = 2
	agCounterChanges      uint32 = 3

	// agStormThreshold flags an abnormal number of AttributeGraph updates or
	// body evaluations occurring during a single idle settle pass.
	agStormThreshold int64 = 50
)

type agProfilerSyms struct {
	hostingViewGraph uintptr
	graphHostGraph   uintptr
	getCounter       func(graph uintptr, query uint32) uint64
}

var (
	agSymsOnce sync.Once
	agSymsVal  *agProfilerSyms
	agSymsErr  error
)

func loadAGProfilerSyms() (*agProfilerSyms, error) {
	agSymsOnce.Do(func() {
		agSymsVal, agSymsErr = initAGProfilerSyms()
	})
	return agSymsVal, agSymsErr
}

func initAGProfilerSyms() (*agProfilerSyms, error) {
	libSwiftUI, err := swiftgo.Open("/System/Library/Frameworks/SwiftUI.framework/SwiftUI")
	if err != nil {
		return nil, fmt.Errorf("open SwiftUI: %w", err)
	}
	hostingViewGraph, err := libSwiftUI.Resolve("$s7SwiftUI13NSHostingViewC9viewGraphAA0dF0Cvg")
	if err != nil {
		return nil, fmt.Errorf("resolve NSHostingView.viewGraph: %w", err)
	}

	var graphHostGraph uintptr
	if libSwiftUICore, err := swiftgo.Open("/System/Library/Frameworks/SwiftUICore.framework/SwiftUICore"); err == nil {
		graphHostGraph, _ = libSwiftUICore.Resolve("$s7SwiftUI9GraphHostC5graphSo10AGGraphRefavg")
	}
	if graphHostGraph == 0 {
		graphHostGraph, err = libSwiftUI.Resolve("$s7SwiftUI9GraphHostC5graphSo10AGGraphRefavg")
		if err != nil {
			return nil, fmt.Errorf("resolve GraphHost.graph: %w", err)
		}
	}

	libAG, err := swiftgo.Open("/System/Library/PrivateFrameworks/AttributeGraph.framework/AttributeGraph")
	if err != nil {
		return nil, fmt.Errorf("open AttributeGraph: %w", err)
	}
	counterSym, err := libAG.Resolve("AGGraphGetCounter")
	if err != nil {
		return nil, fmt.Errorf("resolve AGGraphGetCounter: %w", err)
	}

	syms := &agProfilerSyms{
		hostingViewGraph: hostingViewGraph,
		graphHostGraph:   graphHostGraph,
	}
	purego.RegisterFunc(&syms.getCounter, counterSym)
	return syms, nil
}

type agSample struct {
	nodes        uint64
	transactions uint64
	updates      uint64
	changes      uint64
	ok           bool
	warning      string
}

func sampleAGGraph(view objc.ID) agSample {
	if view == 0 {
		return agSample{warning: "attribute graph profiler: nil hosting view"}
	}
	syms, err := loadAGProfilerSyms()
	if err != nil {
		return agSample{warning: fmt.Sprintf("attribute graph profiler unavailable: %v", err)}
	}
	var empty [7]uintptr
	viewGraph, _, _, _, err := swiftcall.Call(syms.hostingViewGraph, uintptr(view), &empty, 0)
	if err != nil || viewGraph == 0 {
		return agSample{warning: "attribute graph profiler: hosting view has no viewGraph"}
	}
	agGraph, _, _, _, err := swiftcall.Call(syms.graphHostGraph, viewGraph, &empty, 0)
	if err != nil || agGraph == 0 {
		return agSample{warning: "attribute graph profiler: viewGraph has no AGGraphRef"}
	}
	return agSample{
		nodes:        syms.getCounter(agGraph, agCounterNodes),
		transactions: syms.getCounter(agGraph, agCounterTransactions),
		updates:      syms.getCounter(agGraph, agCounterUpdates),
		changes:      syms.getCounter(agGraph, agCounterChanges),
		ok:           true,
	}
}

func buildGraphProfile(before, after agSample) *GraphProfile {
	if !after.ok {
		return &GraphProfile{Warning: after.warning}
	}
	delta := func(a, b uint64) int64 {
		if b <= a {
			return 0
		}
		return int64(b - a)
	}
	profile := &GraphProfile{
		Nodes: int64(after.nodes),
	}
	if before.ok {
		profile.Invalidations = delta(before.transactions, after.transactions)
		profile.Updates = delta(before.updates, after.updates)
		profile.BodyEvals = delta(before.changes, after.changes)
		if profile.Updates > agStormThreshold || profile.BodyEvals > agStormThreshold {
			profile.StormDetected = true
			profile.Warning = fmt.Sprintf(
				"attribute graph storm detected: %d updates, %d body evaluations during settle",
				profile.Updates,
				profile.BodyEvals,
			)
		}
	} else {
		profile.Invalidations = int64(after.transactions)
		profile.Updates = int64(after.updates)
		profile.BodyEvals = int64(after.changes)
	}
	return profile
}
