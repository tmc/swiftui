//go:build darwin && arm64

package swiftui

import (
	"fmt"

	"github.com/tmc/swiftui/internal/swiftuibind"
	"github.com/tmc/swiftui/internal/viewcore"
)

// init registers pure-Go viewcore hooks with zero I/O and zero dlopen calls.
func init() {
	viewcore.Register(viewcore.Hooks{
		WrapView: func(fn viewcore.BuildFunc) any {
			if fn == nil {
				return View{}
			}
			return View{build: func(s *Scope) (swiftuibind.View, error) {
				return fn(s.coreScope())
			}}
		},
		UnwrapView: func(v any) viewcore.BuildFunc {
			var view View
			switch x := v.(type) {
			case nil:
				return nil
			case View:
				view = x
			case Viewable:
				view = x.view()
			default:
				return nil
			}
			return func(cs *viewcore.Scope) (swiftuibind.View, error) {
				return view.materialize(scopeFromCore(cs))
			}
		},
		MaterializeColor: func(cs *viewcore.Scope, c any) (*swiftuibind.Color, error) {
			col, ok := c.(Color)
			if !ok {
				return nil, fmt.Errorf("swiftui: expected Color, got %T", c)
			}
			return col.materialize(scopeFromCore(cs))
		},
		MaterializeFont: func(cs *viewcore.Scope, f any) (*swiftuibind.Font, error) {
			font, ok := f.(Font)
			if !ok {
				return nil, fmt.Errorf("swiftui: expected Font, got %T", f)
			}
			return font.materialize(scopeFromCore(cs))
		},
		MaterializeAlign: func(cs *viewcore.Scope, a any) (*swiftuibind.Alignment, error) {
			align, ok := a.(Alignment)
			if !ok {
				return nil, fmt.Errorf("swiftui: expected Alignment, got %T", a)
			}
			return align.materialize(scopeFromCore(cs))
		},
		ForEachHostingView: func(fn func(uintptr)) {
			if fn == nil {
				return
			}
			_ = runOnAppMain(func() {
				run := runningApp.Load()
				if run == nil {
					return
				}
				for _, w := range run.windows {
					if w == nil || w.host == nil {
						continue
					}
					if hv, err := w.host.hostingView(); err == nil && hv != 0 {
						fn(uintptr(hv))
					}
				}
			})
		},
	})
}
