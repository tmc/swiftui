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
	inputs, err := parseInputs([]string{"live=-"}, false)
	if err != nil {
		t.Fatal(err)
	}
	s := newReportSession(inputs)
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
