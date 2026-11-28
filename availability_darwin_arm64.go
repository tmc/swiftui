//go:build darwin && arm64

package swiftui

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"syscall"
)

// ErrUnavailable is returned when a feature is not available on the running
// macOS version.
var ErrUnavailable = errors.New("swiftui: feature unavailable on this macOS version")

// Feature identifies a macOS-version-gated SwiftUI or framework capability.
type Feature uint8

const (
	// FeaturePopover requires macOS 15.1 or later.
	FeaturePopover Feature = iota + 1
	// FeatureWorkoutKit requires macOS 15.0 or later.
	FeatureWorkoutKit
	// FeatureLiquidGlass requires macOS 26.0 or later.
	FeatureLiquidGlass
	// FeatureChart3D requires macOS 26.0 or later.
	FeatureChart3D
	// FeatureWebPage requires macOS 26.0 or later.
	FeatureWebPage
)

type osVersion struct {
	major int
	minor int
	patch int
}

func (v osVersion) atLeast(major, minor int) bool {
	if v.major != major {
		return v.major > major
	}
	return v.minor >= minor
}

func parseOSVersion(s string) (osVersion, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return osVersion{}, false
	}
	parts := strings.Split(s, ".")
	if len(parts) > 3 {
		return osVersion{}, false
	}
	var nums [3]int
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return osVersion{}, false
		}
		nums[i] = n
	}
	return osVersion{major: nums[0], minor: nums[1], patch: nums[2]}, true
}

func featureAvailable(v osVersion, f Feature) bool {
	switch f {
	case FeaturePopover:
		return v.atLeast(15, 1)
	case FeatureWorkoutKit:
		return v.atLeast(15, 0)
	case FeatureLiquidGlass, FeatureChart3D, FeatureWebPage:
		return v.atLeast(26, 0)
	default:
		return false
	}
}

var cachedOSVersion = sync.OnceValue(func() osVersion {
	raw, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		return osVersion{}
	}
	v, ok := parseOSVersion(raw)
	if !ok {
		return osVersion{}
	}
	return v
})

var currentOSVersion = cachedOSVersion

// Available reports whether f is supported on the running macOS version.
// The OS version is queried lazily on first use and cached for the process.
func Available(f Feature) bool {
	return featureAvailable(currentOSVersion(), f)
}

// WhenAvailable applies mod to v when f is available on the running macOS
// version, or fallback otherwise. A nil modifier leaves v unchanged.
func (v View) WhenAvailable(f Feature, mod Modifier, fallback Modifier) View {
	if Available(f) {
		if mod != nil {
			return mod(v)
		}
		return v
	}
	if fallback != nil {
		return fallback(v)
	}
	return v
}
