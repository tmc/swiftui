//go:build darwin && arm64

package main

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const streamRefreshInterval = 150 * time.Millisecond

// reportSession serializes input and option changes. Its snapshots are built
// once per refresh and published together for the renderer.
type reportSession struct {
	mu              sync.Mutex
	inputs          []inputSpec
	opts            analysisOptions
	latest          atomic.Pointer[comparisonView]
	refreshInterval time.Duration
	now             func() time.Time
}

func newReportSession(inputs []inputSpec) *reportSession {
	s := &reportSession{
		inputs:          inputs,
		opts:            defaultAnalysisOptions(),
		refreshInterval: streamRefreshInterval,
		now:             time.Now,
	}
	s.rebuild()
	return s
}

func (s *reportSession) snapshot() comparisonView {
	return *s.latest.Load()
}

// rebuild runs with the session lock held after initialization.
func (s *reportSession) rebuild() {
	view := buildComparisonWithOptions(s.inputs, s.opts)
	s.latest.Store(&view)
}

func (s *reportSession) apply(opts analysisOptions) {
	if validateAnalysisOptions(opts) != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.opts = opts
	s.rebuild()
}

func (s *reportSession) reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Reload returns the original read error rather than the startup
	// diagnostic, since the caller already prefixes it with "reload error".
	if _, err := readInputFiles(s.inputs); err != nil {
		return err
	}
	s.rebuild()
	return nil
}

// stream consumes stdin and publishes refreshes on the caller's goroutine.
// Callbacks run outside the lock and can read the newly published snapshot.
func (s *reportSession) stream(stdin io.Reader, onResults func(int), onRefresh func(string, error)) {
	s.mu.Lock()
	index := findStreamInput(s.inputs)
	if index < 0 {
		s.mu.Unlock()
		return
	}
	var incoming bytes.Buffer
	incoming.Write(s.inputs[index].Data)
	results := countBenchmarkLines(s.inputs[index].Data)
	interval := s.refreshInterval
	nowFn := s.now
	if nowFn == nil {
		nowFn = time.Now
	}
	s.mu.Unlock()

	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	nextRefresh := nextStreamRefresh(results)
	var lastRefresh time.Time
	refresh := func(status string, err error) {
		s.mu.Lock()
		s.inputs[index].Data = append(s.inputs[index].Data[:0], incoming.Bytes()...)
		s.rebuild()
		s.mu.Unlock()
		lastRefresh = nowFn()
		onRefresh(status, err)
	}
	for scanner.Scan() {
		line := scanner.Text()
		incoming.WriteString(line)
		incoming.WriteByte('\n')
		if strings.HasPrefix(line, "Benchmark") {
			results++
			onResults(results)
			if results == 1 || (results >= nextRefresh && (interval <= 0 || nowFn().Sub(lastRefresh) >= interval)) {
				refresh("Streaming benchmark input", nil)
				nextRefresh = nextStreamRefresh(results)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		refresh("Stopped reading stdin", err)
		return
	}
	refresh("Input complete", nil)
}
