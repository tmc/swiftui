//go:build darwin && arm64

package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type inputSpec struct {
	Label    string
	Path     string
	Stream   bool
	Explicit bool
	Data     []byte
}

var errHelp = errors.New("help requested")

// runCommand handles the command's input and diagnostics before selecting
// a backend. The backend receives a loaded report and its stdin reader.
func runCommand(argv []string, stdin io.Reader, stdinPiped bool, stderr io.Writer, run func(*reportSession, io.Reader) error) int {
	inputs, err := parseInputs(argv[1:], stdinPiped)
	if errors.Is(err, errHelp) {
		printUsage(stderr, argv[0])
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "%v\n\n", err)
		printUsage(stderr, argv[0])
		return 1
	}
	if err := loadInputs(inputs); err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}
	if err := run(newReportSession(inputs), stdin); err != nil {
		log.New(stderr, "", log.LstdFlags).Print(err)
		return 1
	}
	return 0
}

func printUsage(stderr io.Writer, argv0 string) {
	name := filepath.Base(argv0)
	fmt.Fprintf(stderr, "usage: %s [label=]path|- ...\n", name)
	fmt.Fprintf(stderr, "examples:\n")
	fmt.Fprintf(stderr, "  %s bench-old.txt bench-new.txt\n", name)
	fmt.Fprintf(stderr, "  go test -bench=. | %s bench-old.txt\n", name)
	fmt.Fprintf(stderr, "  go test -bench=. | %s old=bench-old.txt live=-\n", name)
}

func parseInputs(args []string, stdinPiped bool) ([]inputSpec, error) {
	for _, arg := range args {
		if arg == "-h" || arg == "-help" || arg == "--help" {
			return nil, errHelp
		}
	}
	if len(args) == 0 && !stdinPiped {
		return nil, errors.New("benchview needs at least one file or piped stdin")
	}

	var (
		inputs    []inputSpec
		seen      = make(map[string]bool)
		hasStream bool
	)
	for _, arg := range args {
		spec, err := parseInput(arg)
		if err != nil {
			return nil, err
		}
		if spec.Stream {
			if !stdinPiped {
				return nil, errors.New(`stdin input "-" requires piped or redirected stdin`)
			}
			if hasStream {
				return nil, errors.New("benchview accepts at most one stdin input")
			}
			hasStream = true
		}
		label, err := reserveLabel(spec.Label, spec.Explicit, seen)
		if err != nil {
			return nil, err
		}
		spec.Label = label
		inputs = append(inputs, spec)
	}
	if stdinPiped && !hasStream {
		label, err := reserveLabel("stdin", false, seen)
		if err != nil {
			return nil, err
		}
		inputs = append(inputs, inputSpec{
			Label:  label,
			Path:   "-",
			Stream: true,
		})
	}
	if len(inputs) == 0 {
		return nil, errors.New("benchview needs at least one input")
	}
	return inputs, nil
}

func parseInput(arg string) (inputSpec, error) {
	if arg == "" {
		return inputSpec{}, errors.New("empty input")
	}
	spec := inputSpec{Path: arg}
	if i := strings.Index(arg, "="); i > 0 {
		if _, err := os.Stat(arg); err != nil {
			spec.Label = arg[:i]
			spec.Path = arg[i+1:]
			spec.Explicit = true
			if spec.Label == "" || spec.Path == "" {
				return inputSpec{}, fmt.Errorf("invalid input %q", arg)
			}
		}
	}
	if spec.Path == "-" {
		spec.Stream = true
		if spec.Label == "" {
			spec.Label = "stdin"
		}
		return spec, nil
	}
	if spec.Label == "" {
		spec.Label = filepath.Base(spec.Path)
		if spec.Label == "." || spec.Label == string(filepath.Separator) || spec.Label == "" {
			spec.Label = spec.Path
		}
	}
	return spec, nil
}

func reserveLabel(label string, explicit bool, seen map[string]bool) (string, error) {
	if !seen[label] {
		seen[label] = true
		return label, nil
	}
	if explicit {
		return "", fmt.Errorf("duplicate input label %q", label)
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s-%d", label, i)
		if seen[candidate] {
			continue
		}
		seen[candidate] = true
		return candidate, nil
	}
}

func loadInputs(inputs []inputSpec) error {
	path, err := readInputFiles(inputs)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	return nil
}

func readInputFiles(inputs []inputSpec) (string, error) {
	loaded := make([][]byte, len(inputs))
	for i := range inputs {
		if inputs[i].Stream {
			continue
		}
		path := inputs[i].Path
		data, err := os.ReadFile(path)
		if err != nil {
			return path, err
		}
		loaded[i] = data
	}
	for i := range inputs {
		if inputs[i].Stream {
			continue
		}
		inputs[i].Data = loaded[i]
	}
	return "", nil
}

func findStreamInput(inputs []inputSpec) int {
	for i, input := range inputs {
		if input.Stream {
			return i
		}
	}
	return -1
}

func summarizeInputs(inputs []inputSpec) string {
	if len(inputs) == 0 {
		return "no inputs"
	}
	labels := make([]string, 0, len(inputs))
	for _, input := range inputs {
		labels = append(labels, input.Label)
	}
	if len(labels) <= 3 {
		return strings.Join(labels, ", ")
	}
	return fmt.Sprintf("%s, +%d more", strings.Join(labels[:3], ", "), len(labels)-3)
}

func streamLabel(inputs []inputSpec) string {
	for _, input := range inputs {
		if input.Stream {
			return input.Label
		}
	}
	return "none"
}

func initialStatus(inputs []inputSpec) string {
	if findStreamInput(inputs) >= 0 {
		return "Waiting for stdin"
	}
	if len(inputs) == 1 {
		return "Loaded 1 input"
	}
	return fmt.Sprintf("Loaded %d inputs", len(inputs))
}

func stdinAvailable() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice == 0
}

func countBenchmarkLines(data []byte) int {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	n := 0
	for scanner.Scan() {
		if strings.HasPrefix(scanner.Text(), "Benchmark") {
			n++
		}
	}
	return n
}

func nextStreamRefresh(results int) int {
	switch {
	case results < 1:
		return 1
	case results < 4:
		return results + 1
	default:
		return results + 4
	}
}
