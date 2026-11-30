//go:build darwin && arm64

package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCommandUsesSharedBackendInputs(t *testing.T) {
	var stderr bytes.Buffer
	run := func(*reportSession, io.Reader) error {
		t.Error("backend ran for missing input")
		return nil
	}
	if exit := runCommand([]string{"/test/benchview"}, strings.NewReader(""), false, &stderr, run); exit != 1 {
		t.Fatalf("missing input exit = %d", exit)
	}
	if got := stderr.String(); !strings.HasPrefix(got, "benchview needs at least one file or piped stdin\n\nusage: benchview [label=]path|- ...\n") {
		t.Fatalf("missing input diagnostic = %q", got)
	}

	old := filepath.Join(t.TempDir(), "baseline.txt")
	if err := os.WriteFile(old, []byte("BenchmarkThing-8 100 10 ns/op\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stderr.Reset()
	ran := false
	exit := runCommand([]string{"benchview", "old=" + old}, strings.NewReader("BenchmarkThing-8 100 12 ns/op\n"), true, &stderr,
		func(s *reportSession, stdin io.Reader) error {
			ran = true
			view := s.snapshot()
			if view.Inputs != 2 || view.StreamingLabel != "stdin" || view.Mode != "stream-compare" {
				t.Errorf("initial comparison = %+v", view)
			}
			var changes []string
			s.stream(stdin, func(n int) {
				if n != 1 {
					t.Errorf("live results = %d, want 1", n)
				}
			}, func(status string, err error) {
				if err != nil {
					t.Error(err)
				}
				changes = append(changes, status)
				if got := s.snapshot().LiveResults; got != 1 {
					t.Errorf("report live results = %d, want 1", got)
				}
			})
			if want := []string{"Streaming benchmark input", "Input complete"}; !reflect.DeepEqual(changes, want) {
				t.Errorf("stream status sequence = %q, want %q", changes, want)
			}
			return nil
		})
	if !ran || exit != 0 || stderr.Len() != 0 {
		t.Fatalf("command run = %v, exit = %d, stderr = %q", ran, exit, stderr.String())
	}
}

type failingReader struct{ err error }

func (r failingReader) Read([]byte) (int, error) { return 0, r.err }

func TestReportSessionPreservesStreamBatchesOnFailure(t *testing.T) {
	inputs, err := parseInputs([]string{"live=-"}, true)
	if err != nil {
		t.Fatal(err)
	}
	s := newReportSession(inputs)
	s.refreshInterval = 0
	failure := errors.New("fixture stdin failed")
	stdin := io.MultiReader(strings.NewReader(strings.Repeat("BenchmarkThing-8 100 10 ns/op\n", 9)), failingReader{failure})
	var refreshes []int
	var terminal error
	s.stream(stdin, func(int) {}, func(status string, err error) {
		refreshes = append(refreshes, s.snapshot().LiveResults)
		if status != "Streaming benchmark input" {
			if status != "Stopped reading stdin" {
				t.Errorf("terminal status = %q", status)
			}
			terminal = err
		}
	})
	if want := []int{1, 2, 3, 4, 8, 9}; !reflect.DeepEqual(refreshes, want) || !errors.Is(terminal, failure) {
		t.Fatalf("stream refreshes = %v, error = %v, want %v and %v", refreshes, terminal, want, failure)
	}
}

func TestReportSessionThrottlesFastStream(t *testing.T) {
	inputs, err := parseInputs([]string{"live=-"}, true)
	if err != nil {
		t.Fatal(err)
	}
	s := newReportSession(inputs)
	stdin := strings.NewReader(strings.Repeat("BenchmarkThing-8 100 10 ns/op\n", 100))
	refreshes := 0
	s.stream(stdin, func(int) {}, func(string, error) {
		refreshes++
	})
	if refreshes > 5 {
		t.Fatalf("fast 100-line stream triggered %d refreshes, want throttled <= 5", refreshes)
	}
	if got := s.snapshot().LiveResults; got != 100 {
		t.Fatalf("final LiveResults = %d, want 100", got)
	}
}

func TestReportSessionAtomicReloadAndInvalidApply(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "old.txt")
	f2 := filepath.Join(dir, "new.txt")
	if err := os.WriteFile(f1, []byte("BenchmarkA-8 1 10 ns/op\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("BenchmarkA-8 1 20 ns/op\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	inputs, err := parseInputs([]string{f1, f2}, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := loadInputs(inputs); err != nil {
		t.Fatal(err)
	}
	s := newReportSession(inputs)
	before := s.snapshot()

	// Update f1 and remove f2; reload must fail without mutating f1's data in s.inputs.
	if err := os.WriteFile(f1, []byte("BenchmarkA-8 1 999 ns/op\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(f2); err != nil {
		t.Fatal(err)
	}
	if err := s.reload(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("partial reload err = %v, want ErrNotExist", err)
	}
	if string(s.inputs[0].Data) != "BenchmarkA-8 1 10 ns/op\n" {
		t.Fatalf("partial reload corrupted inputs[0].Data = %q", string(s.inputs[0].Data))
	}

	// Applying invalid options must not wipe the dashboard snapshot.
	bad := defaultAnalysisOptions()
	bad.Filter = "(unclosed"
	s.apply(bad)
	after := s.snapshot()
	if after.Error != "" || after.Options != before.Options || len(after.Tables) != len(before.Tables) {
		t.Fatalf("invalid apply mutated session snapshot: %+v", after)
	}
}

func TestCommandHelpFlag(t *testing.T) {
	for _, flag := range []string{"-h", "--help"} {
		var stderr bytes.Buffer
		ran := false
		exit := runCommand([]string{"/test/benchview", flag}, strings.NewReader(""), false, &stderr, func(*reportSession, io.Reader) error {
			ran = true
			return nil
		})
		if exit != 0 || ran || !strings.Contains(stderr.String(), "usage: benchview") {
			t.Fatalf("flag %s: exit=%d ran=%v stderr=%q", flag, exit, ran, stderr.String())
		}
	}
}

func TestReportSessionReloadUsesAppliedOptions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bench.txt")
	write := func(line string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("BenchmarkThing-8 100 10 ns/op\n")
	inputs, err := parseInputs([]string{path}, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := loadInputs(inputs); err != nil {
		t.Fatal(err)
	}
	s := newReportSession(inputs)
	opts := defaultAnalysisOptions()
	opts.Format = formatCSV
	s.apply(opts)
	first := s.snapshot()
	if first.Preview == "" || first.Options != opts {
		t.Fatalf("applied options = %+v, preview = %q", first.Options, first.Preview)
	}

	write("BenchmarkThing-8 100 15 ns/op\n")
	if err := s.reload(); err != nil {
		t.Fatal(err)
	}
	second := s.snapshot()
	if second.Options != opts || second.Preview == first.Preview || second.Rows != 1 {
		t.Fatalf("reloaded report = %+v", second)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := s.reload(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("reload of missing file = %v", err)
	}
	if latest := s.snapshot(); latest.Options != opts || latest.Preview != second.Preview {
		t.Fatalf("failed reload changed the published report: %+v", latest)
	}
}
