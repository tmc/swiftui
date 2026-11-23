//go:build darwin && arm64

// Package unwindtest provides a native backtrace witness for tests.
package unwindtest

var CallerPC, TargetPC uintptr
