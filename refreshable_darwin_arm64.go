//go:build darwin && arm64 && !portableui

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// Refreshable marks v as refreshable, invoking action when the user triggers
// a refresh gesture (such as pull-to-refresh on a scrollable list).
// A nil action leaves v unchanged.
func (v View) Refreshable(action func()) View {
	if action == nil {
		return v
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		inner, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.Refreshable(inner, action)
		if err != nil {
			return nil, fmt.Errorf("swiftui: Refreshable: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
