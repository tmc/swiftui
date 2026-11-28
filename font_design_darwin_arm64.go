//go:build darwin && arm64

package swiftui

import (
	"fmt"
	"math"

	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/swiftuifont"
)

// FontDesign selects a SwiftUI system font design.
type FontDesign uint8

const (
	FontDesignDefault FontDesign = iota
	FontDesignSerif
	FontDesignRounded
	FontDesignMonospaced
)

// String returns the Swift case name of d.
func (d FontDesign) String() string {
	return d.toFontBind().String()
}

func (d FontDesign) toFontBind() swiftuifont.FontDesign {
	switch d {
	case FontDesignSerif:
		return swiftuifont.FontDesignSerif
	case FontDesignRounded:
		return swiftuifont.FontDesignRounded
	case FontDesignMonospaced:
		return swiftuifont.FontDesignMonospaced
	default:
		return swiftuifont.FontDesignDefault
	}
}

// FontSystemDesign returns a system [Font] with the given point size, weight,
// and design. An unknown design uses [FontDesignDefault].
func FontSystemDesign(size float64, weight Weight, design FontDesign) Font {
	return Font{build: func(s *Scope) (*swiftuibind.Font, error) {
		if !(size > 0) || math.IsInf(size, 0) {
			return nil, fmt.Errorf("swiftui: FontSystemDesign: size must be positive and finite")
		}
		d := design.toFontBind()
		out, err := systemFont(s, size, &weight, &d)
		if err != nil {
			return nil, fmt.Errorf("swiftui: FontSystemDesign: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
