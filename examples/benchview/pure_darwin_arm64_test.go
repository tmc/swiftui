//go:build benchviewpure

package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ui "github.com/tmc/swiftui/pure"
)

func TestPurePresenterRendersReportAndAppliedPreview(t *testing.T) {
	base := []byte(strings.Repeat("BenchmarkThing-8 100 10 ns/op\n", 6))
	report := newReportSession([]inputSpec{{Label: "baseline", Data: base}, {Label: "live", Stream: true}})
	p := newBenchPresenter(report)
	report.stream(strings.NewReader(strings.Repeat("BenchmarkThing-8 100 12 ns/op\n", 6)), p.results.Set, p.refreshStream)
	if p.results.Get() != 6 || p.progress.Get().status != "Input complete" || report.snapshot().Compared != 1 {
		t.Fatalf("report did not publish stream results: %+v", report.snapshot())
	}

	check := func(name string, view ui.Viewable) {
		t.Helper()
		path := filepath.Join(t.TempDir(), name+".png")
		if err := onBenchviewMain(func() error { return ui.RenderPNG(path, view, 960, 720, 1) }); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		cfg, err := png.DecodeConfig(f)
		if err != nil || cfg.Width != 960 || cfg.Height != 720 {
			t.Fatalf("%s dimensions = %d×%d, %v", name, cfg.Width, cfg.Height, err)
		}
	}
	check("dashboard", p.render())
	check("options", p.options(report.snapshot()))
	p.format.Set(formatIndex(formatCSV))
	p.draft[5].Set("invalid")
	p.apply()
	if p.optionErr.Get() == "" || report.snapshot().Options.Format != formatDashboard {
		t.Fatal("invalid options unexpectedly changed report")
	}
	p.draft[5].Set("0.05")
	p.apply()
	if v := report.snapshot(); p.optionErr.Get() != "" || v.Options.Format != formatCSV || !strings.Contains(v.Preview, "Thing-8") {
		t.Fatalf("apply did not publish CSV preview: %+v", v)
	}
	check("csv", p.render())
	p.defaults()
	if v := report.snapshot(); v.Options.Format != formatDashboard || v.Options.Alpha != defaultAnalysisOptions().Alpha {
		t.Fatalf("defaults did not restore report options: %+v", v.Options)
	}
}

var benchviewMainWork = make(chan func())

func TestMain(m *testing.M) {
	done := make(chan int, 1)
	go func() { done <- m.Run() }()
	for {
		select {
		case fn := <-benchviewMainWork:
			fn()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func onBenchviewMain(fn func() error) error {
	done := make(chan error, 1)
	benchviewMainWork <- func() { done <- fn() }
	return <-done
}
