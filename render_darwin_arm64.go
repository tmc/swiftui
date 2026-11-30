//go:build darwin && arm64

package swiftui

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// RenderPNG renders root into a PNG file without opening a window. Width and
// height are in points. A non-positive scale defaults to 1. The file is written
// atomically. Call RenderPNG on the macOS main thread via [Main], or while
// [Run] is servicing the main queue.
func RenderPNG(path string, root Viewable, width, height, scale float64) error {
	switch {
	case root == nil:
		return fmt.Errorf("swiftui: render png: nil root view")
	case path == "":
		return fmt.Errorf("swiftui: render png: empty path")
	case !validWindowSize(width, height):
		return fmt.Errorf("swiftui: render png: width and height must be positive and finite")
	case math.IsInf(scale, 1):
		return fmt.Errorf("swiftui: render png: scale must be finite")
	case !(scale > 0):
		scale = 1
	}
	if _, err := RenderHostingPNG(path, root, RenderOptions{
		Width:  width,
		Height: height,
		Scale:  scale,
	}); err != nil {
		return fmt.Errorf("swiftui: render png: %w", err)
	}
	return nil
}

var errEncodePNG = errors.New("failed to encode png representation")

// renderPath reproduces Swift String(cString:) decoding of the legacy path.
func renderPath(path string) string {
	path, _, _ = strings.Cut(path, "\x00")
	if utf8.ValidString(path) {
		return path
	}

	var out strings.Builder
	for len(path) > 0 {
		r, n := utf8.DecodeRuneInString(path)
		if r == utf8.RuneError && n == 1 {
			// Consume an incomplete prefix as a single decoding error.
			for n < len(path) && !utf8.FullRuneInString(path[:n+1]) {
				n++
			}
		}
		out.WriteRune(r)
		path = path[n:]
	}
	return out.String()
}
