//go:build darwin && arm64

// Command benchview renders a live benchstat comparison window.
//
// It reads a baseline benchmark file from the first argument and consumes
// benchmark output from standard input, updating the comparison as new results
// arrive.
//
// Usage:
//
//	go test -bench=. -count=10 | tee bench2.txt | CGO_ENABLED=0 go -C examples/benchview run . bench1.txt
package main

import (
	"os"
	"runtime"
)

func init() { runtime.LockOSThread() }

func main() {
	os.Exit(runCommand(os.Args, os.Stdin, stdinAvailable(), os.Stderr, runBackend))
}
