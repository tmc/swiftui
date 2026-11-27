//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
)

// OnOpenURL registers a handler invoked when the system opens a URL directed at v.
// The callback receives the URL string. A nil action leaves v unchanged.
func (v View) OnOpenURL(action func(string)) View {
	if action == nil {
		return v
	}
	return View{build: func(s *Scope) (swiftuibind.View, error) {
		base, err := v.materialize(s)
		if err != nil {
			return nil, err
		}
		out, err := s.lib.OnOpenURLPerform(base, func(u *swiftuibind.URL) {
			if u == nil {
				return
			}
			action(u.String())
		})
		if err != nil {
			return nil, fmt.Errorf("swiftui: OnOpenURL: %w", err)
		}
		s.Track(out)
		return out, nil
	}}
}
