//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/swiftuifont"
)

// SystemFont returns the system font with the default weight and design.
func SystemFont(size float64) Font {
	return Font{build: func(s *Scope) (*swiftuibind.Font, error) {
		out, err := systemFont(s, size, nil, nil)
		if err != nil {
			return nil, fmt.Errorf("swiftui: system font: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

// RoundedSystemFont returns the system font with the rounded design.
func RoundedSystemFont(size float64, weight Weight) Font {
	return Font{build: func(s *Scope) (*swiftuibind.Font, error) {
		design := swiftuifont.FontDesignRounded
		out, err := systemFont(s, size, &weight, &design)
		if err != nil {
			return nil, fmt.Errorf("swiftui: rounded system font: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}

func systemFont(s *Scope, size float64, weight *Weight, design *swiftuifont.FontDesign) (*swiftuibind.Font, error) {
	lib := swiftuifont.Default()
	if err := lib.Err(); err != nil {
		return nil, err
	}
	var localWeight *swiftuifont.FontWeight
	if weight != nil {
		w := fontWeight(s.lib.FontWeight(), *weight)
		if w == nil {
			return nil, s.valueError()
		}
		defer w.Close()
		ownWeight, err := copySwiftValue(lib.SwiftLibrary(), w.SwiftValue())
		if err != nil {
			return nil, err
		}
		defer ownWeight.Close()
		localWeight, err = lib.FontWeight().AdoptSwiftValue(ownWeight)
		if err != nil {
			return nil, err
		}
	}
	font, err := lib.Font().SystemSize(size, localWeight, design)
	if err != nil {
		return nil, err
	}
	defer font.Close()
	ownFont, err := copySwiftValue(s.lib.SwiftLibrary(), font.SwiftValue())
	if err != nil {
		return nil, err
	}
	out, err := s.lib.Font().AdoptSwiftValue(ownFont)
	if err != nil {
		_ = ownFont.Close()
	}
	return out, err
}
